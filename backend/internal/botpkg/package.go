package botpkg

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"io"
	"path"
	"sort"
	"strings"
	"time"

	"cove/backend/internal/marketplace"
)

// File names inside a package.
const (
	FileManifest  = "manifest.json"
	FileRules     = "rules.json"
	FileWasm      = "bot.wasm"
	FileChecksums = "checksums.sha256"
	FileSignature = "checksums.sha256.sig"
)

// Codes of a package Error. They are stable: the admin screen translates them.
const (
	CodeBadZip           = "bad_zip"
	CodeTooLarge         = "too_large"
	CodeTooManyFiles     = "too_many_files"
	CodeUnsafePath       = "unsafe_path"
	CodeZipBomb          = "zip_bomb"
	CodeUnknownFile      = "unknown_file"
	CodeMissingFile      = "missing_file"
	CodeUnexpectedFile   = "unexpected_file"
	CodeManifestInvalid  = "manifest_invalid"
	CodeRulesInvalid     = "rules_invalid"
	CodeWasmInvalid      = "wasm_invalid"
	CodeAvatarInvalid    = "avatar_invalid"
	CodeChecksumMismatch = "checksum_mismatch"
	CodeBadSignature     = "bad_signature"
	CodeUnsigned         = "unsigned"
	CodeServerTooOld     = "server_too_old"
)

// Error is a refused package: a stable Code and a human readable Detail (naming the file or field).
type Error struct {
	Code   string
	Detail string
}

func (e *Error) Error() string { return "bot package: " + e.Code + ": " + e.Detail }

func fail(code, format string, args ...any) error {
	return &Error{Code: code, Detail: fmt.Sprintf(format, args...)}
}

// Limits bound what a package may contain, so a hostile file cannot make the server do unbounded work.
type ReadLimits struct {
	// MaxPackageBytes is the size of the .covebot file itself.
	MaxPackageBytes int64
	// MaxUncompressedBytes is the total size of everything inside after decompression.
	MaxUncompressedBytes int64
	// MaxFiles is the number of entries in the zip.
	MaxFiles int
}

// DefaultLimits are the limits for a package of at most maxPackageMB megabytes.
func DefaultLimits(maxPackageMB int) ReadLimits {
	return ReadLimits{
		MaxPackageBytes:      int64(maxPackageMB) << 20,
		MaxUncompressedBytes: int64(maxPackageMB) << 22, // wasm compresses about 3:1
		MaxFiles:             16,
	}
}

// Per-file limits.
const (
	maxRulesBytes     = 256 << 10
	maxAvatarBytes    = 256 << 10
	maxAvatarPixels   = 512
	maxTextFileBytes  = 128 << 10 // README, LICENSE
	maxChecksumsBytes = 32 << 10
	maxSigBytes       = 1 << 10
	// A compression ratio above this on a file over minBombBytes is a zip bomb.
	maxRatio     = 200
	minBombBytes = 1 << 20
)

// Options control how a package is read.
type Options struct {
	Limits ReadLimits
	// PublicKey verifies the package signature. Nil means no signature can be verified.
	PublicKey ed25519.PublicKey
	// RequireSignature refuses a package without a valid signature.
	RequireSignature bool
}

// Package is a package that passed every check.
type Package struct {
	Manifest    *Manifest
	ManifestRaw []byte
	Rules       *Rules
	RulesRaw    []byte
	Wasm        []byte
	Avatar      []byte
	// SHA256 is the hex digest of the whole .covebot file; WasmSHA256 that of bot.wasm.
	SHA256     string
	WasmSHA256 string
	// Checksummed is true when the package carried checksums.sha256 and every file matched it.
	Checksummed bool
	// Signed is true when the package signature verified against Options.PublicKey.
	Signed bool
	// SignaturePresent is true when the package carried a signature (verified or not).
	SignaturePresent bool
	// Official is true when the signature verified against one of Cove's own publisher keys
	// (marketplace.OfficialPublicKeys), whatever key this server trusts. Only then does the bot get the verified
	// badge; a package signed by any other key is merely Signed.
	Official bool
}

// allowedExtra are optional documentation files (read, size checked, kept out of the install).
var allowedExtra = map[string]bool{"README.md": true, "LICENSE": true, "LICENSE.md": true, "CHANGELOG.md": true}

// Read opens a .covebot file and checks everything in it: zip structure and names, sizes (declared and actual), the
// manifest, the rules, the code's header, the avatar, the checksums and the signature.
func Read(data []byte, opt Options) (*Package, error) {
	lim := opt.Limits
	if lim.MaxPackageBytes == 0 {
		lim = DefaultLimits(8)
	}
	if int64(len(data)) > lim.MaxPackageBytes {
		return nil, fail(CodeTooLarge, "the package is larger than %d MB", lim.MaxPackageBytes>>20)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fail(CodeBadZip, "not a zip file")
	}
	if len(zr.File) > lim.MaxFiles {
		return nil, fail(CodeTooManyFiles, "more than %d files", lim.MaxFiles)
	}
	files, err := readEntries(zr, lim)
	if err != nil {
		return nil, err
	}

	sum := sha256.Sum256(data)
	pkg := &Package{SHA256: hex.EncodeToString(sum[:])}

	raw, ok := files[FileManifest]
	if !ok {
		return nil, fail(CodeMissingFile, "%s is missing", FileManifest)
	}
	m, err := ParseManifest(raw)
	if err != nil {
		return nil, fail(CodeManifestInvalid, "%s", err.Error())
	}
	pkg.Manifest, pkg.ManifestRaw = m, raw

	if err := checkFileSet(m, files); err != nil {
		return nil, err
	}
	if m.HasRules() {
		pkg.RulesRaw = files[FileRules]
		if len(pkg.RulesRaw) > maxRulesBytes {
			return nil, fail(CodeTooLarge, "%s is larger than %d KB", FileRules, maxRulesBytes>>10)
		}
		if pkg.Rules, err = ParseRules(pkg.RulesRaw); err != nil {
			return nil, fail(CodeRulesInvalid, "%s", err.Error())
		}
	}
	if err := m.CheckSettings(pkg.Rules); err != nil {
		return nil, fail(CodeManifestInvalid, "%s", err.Error())
	}
	if m.HasCode() {
		pkg.Wasm = files[FileWasm]
		if len(pkg.Wasm) < 8 || !bytes.HasPrefix(pkg.Wasm, []byte{0x00, 'a', 's', 'm', 0x01, 0x00, 0x00, 0x00}) {
			return nil, fail(CodeWasmInvalid, "%s is not a WebAssembly module", FileWasm)
		}
		ws := sha256.Sum256(pkg.Wasm)
		pkg.WasmSHA256 = hex.EncodeToString(ws[:])
	}
	if m.Avatar != "" {
		pkg.Avatar = files[m.Avatar]
		if err := checkAvatar(pkg.Avatar); err != nil {
			return nil, err
		}
	}
	if err := verifyChecksums(pkg, files, opt); err != nil {
		return nil, err
	}
	if opt.RequireSignature && !pkg.Signed {
		return nil, fail(CodeUnsigned, "this server only accepts signed packages")
	}
	return pkg, nil
}

// readEntries reads every entry through a limit, whatever its header claims: a file that unpacks to more than its
// limit, or more than the total, is refused as soon as the limit is crossed.
func readEntries(zr *zip.Reader, lim ReadLimits) (map[string][]byte, error) {
	files := make(map[string][]byte, len(zr.File))
	seen := map[string]bool{}
	var total int64
	for _, f := range zr.File {
		name := f.Name
		if f.FileInfo().IsDir() {
			if err := safeName(strings.TrimSuffix(name, "/")); err != nil {
				return nil, err
			}
			continue
		}
		if err := safeName(name); err != nil {
			return nil, err
		}
		if f.Mode()&0o170000 != 0 && !f.Mode().IsRegular() {
			return nil, fail(CodeUnsafePath, "%q is not a plain file", name)
		}
		fold := strings.ToLower(name)
		if seen[fold] {
			return nil, fail(CodeUnsafePath, "%q appears twice", name)
		}
		seen[fold] = true
		max := fileLimit(name, lim)
		if int64(f.UncompressedSize64) > max {
			return nil, fail(CodeTooLarge, "%q is larger than %d KB", name, max>>10)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fail(CodeBadZip, "cannot open %q", name)
		}
		body, err := io.ReadAll(io.LimitReader(rc, max+1))
		_ = rc.Close()
		if err != nil {
			return nil, fail(CodeBadZip, "cannot read %q", name)
		}
		if int64(len(body)) > max {
			return nil, fail(CodeZipBomb, "%q unpacks to more than it says (limit %d KB)", name, max>>10)
		}
		if f.CompressedSize64 > 0 && int64(len(body)) > minBombBytes && int64(len(body))/int64(f.CompressedSize64) > maxRatio {
			return nil, fail(CodeZipBomb, "%q is compressed suspiciously well", name)
		}
		total += int64(len(body))
		if total > lim.MaxUncompressedBytes {
			return nil, fail(CodeZipBomb, "the package unpacks to more than %d MB", lim.MaxUncompressedBytes>>20)
		}
		files[name] = body
	}
	return files, nil
}

// safeName refuses a name that could land outside the package or confuse a path check: absolute paths, "..",
// backslashes, drive letters, NUL and control characters, dot segments, and anything not made of plain characters.
func safeName(name string) error {
	bad := func() error { return fail(CodeUnsafePath, "%q is not a safe file name", name) }
	if name == "" || len(name) > 120 || strings.HasPrefix(name, "/") || strings.ContainsAny(name, "\\:") {
		return bad()
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f || r > 0x7e {
			return bad()
		}
	}
	if path.Clean(name) != name {
		return bad()
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return bad()
		}
	}
	return nil
}

func fileLimit(name string, lim ReadLimits) int64 {
	switch name {
	case FileManifest:
		return maxManifestSize
	case FileRules:
		return maxRulesBytes
	case FileWasm:
		return lim.MaxUncompressedBytes
	case FileChecksums:
		return maxChecksumsBytes
	case FileSignature:
		return maxSigBytes
	}
	if strings.HasSuffix(name, ".png") {
		return maxAvatarBytes
	}
	return maxTextFileBytes
}

// checkFileSet makes sure the package has the files its kind needs and nothing else.
func checkFileSet(m *Manifest, files map[string][]byte) error {
	want := map[string]bool{FileManifest: true, FileChecksums: true, FileSignature: true}
	if m.HasRules() {
		want[FileRules] = true
	}
	if m.HasCode() {
		want[FileWasm] = true
	}
	if m.Avatar != "" {
		want[m.Avatar] = true
	}
	for name := range files {
		if !want[name] && !allowedExtra[name] {
			return fail(CodeUnknownFile, "%q is not part of a %s package", name, m.Kind)
		}
	}
	for name := range want {
		if name == FileChecksums || name == FileSignature {
			continue
		}
		if _, ok := files[name]; !ok {
			return fail(CodeMissingFile, "%s is missing", name)
		}
	}
	if m.Kind == KindRules {
		if _, ok := files[FileWasm]; ok {
			return fail(CodeUnexpectedFile, "a rules package must not contain %s", FileWasm)
		}
	}
	if m.Kind == KindWasm {
		if _, ok := files[FileRules]; ok {
			return fail(CodeUnexpectedFile, "a wasm package must not contain %s", FileRules)
		}
	}
	return nil
}

func checkAvatar(img []byte) error {
	if len(img) > maxAvatarBytes {
		return fail(CodeAvatarInvalid, "the avatar is larger than %d KB", maxAvatarBytes>>10)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(img))
	if err != nil {
		return fail(CodeAvatarInvalid, "the avatar is not a PNG image")
	}
	if cfg.Width != cfg.Height || cfg.Width < 32 || cfg.Width > maxAvatarPixels {
		return fail(CodeAvatarInvalid, "the avatar must be square, 32 to %d pixels", maxAvatarPixels)
	}
	return nil
}

// verifyChecksums checks checksums.sha256 (sha256sum format) against every other file, and the optional detached
// ed25519 signature of it (base64, the same scheme as the marketplace catalog).
func verifyChecksums(pkg *Package, files map[string][]byte, opt Options) error {
	sums, hasSums := files[FileChecksums]
	sig, hasSig := files[FileSignature]
	pkg.SignaturePresent = hasSig
	if hasSig && !hasSums {
		return fail(CodeBadSignature, "%s needs %s", FileSignature, FileChecksums)
	}
	if !hasSums {
		return nil
	}
	listed := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(string(sums), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		digest, name, ok := strings.Cut(line, "  ")
		if !ok || len(digest) != 64 {
			return fail(CodeChecksumMismatch, "%s has a line that is not 'sha256  file'", FileChecksums)
		}
		if _, dup := listed[name]; dup {
			return fail(CodeChecksumMismatch, "%q is listed twice", name)
		}
		listed[name] = strings.ToLower(digest)
	}
	for name, body := range files {
		if name == FileChecksums || name == FileSignature {
			continue
		}
		sum := sha256.Sum256(body)
		got, ok := listed[name]
		if !ok {
			return fail(CodeChecksumMismatch, "%q is not listed in %s", name, FileChecksums)
		}
		if got != hex.EncodeToString(sum[:]) {
			return fail(CodeChecksumMismatch, "%q does not match its checksum", name)
		}
		delete(listed, name)
	}
	for name := range listed {
		return fail(CodeChecksumMismatch, "%q is listed in %s but not in the package", name, FileChecksums)
	}
	pkg.Checksummed = true
	if !hasSig {
		return nil
	}
	if marketplace.VerifyOfficial(sums, sig) {
		pkg.Official, pkg.Signed = true, true
		return nil
	}
	if opt.PublicKey == nil {
		return nil // present, but this server has no key to check it with
	}
	if err := marketplace.Verify(opt.PublicKey, sums, sig); err != nil {
		return fail(CodeBadSignature, "the signature does not match this server's trusted key")
	}
	pkg.Signed = true
	return nil
}

// ---- Building ----------------------------------------------------------------------------------------------------- //

// Pack builds a .covebot from files (name -> content). It adds checksums.sha256 and, with a key, the signature. The
// zip is deterministic: sorted names and a fixed time.
func Pack(files map[string][]byte, key ed25519.PrivateKey) ([]byte, error) {
	all := map[string][]byte{}
	for k, v := range files {
		all[k] = v
	}
	delete(all, FileChecksums)
	delete(all, FileSignature)
	names := make([]string, 0, len(all))
	for n := range all {
		names = append(names, n)
	}
	sort.Strings(names)
	var sums strings.Builder
	for _, n := range names {
		h := sha256.Sum256(all[n])
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(h[:]), n)
	}
	all[FileChecksums] = []byte(sums.String())
	if key != nil {
		all[FileSignature] = []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(key, all[FileChecksums])))
	}
	names = names[:0]
	for n := range all {
		names = append(names, n)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range names {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(all[n]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// IsError reports whether err is a package Error with the given code.
func IsError(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}
