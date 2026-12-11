package botpkg

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// BuildWasm compiles the Go package in dir to a WebAssembly reactor module with the standard Go toolchain (GOOS=wasip1,
// -buildmode=c-shared), and returns the bytes. It is what `covebot build` and the tests use for Go bots.
func BuildWasm(ctx context.Context, dir string) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "covebot-build-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	out := filepath.Join(tmp, "bot.wasm")
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-ldflags=-s -w", "-buildmode=c-shared", "-o", out, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0", "GOWORK=off")
	if msg, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go build failed: %w\n%s", err, msg)
	}
	return os.ReadFile(out)
}

// PackDir reads the files of a bot directory (manifest.json, rules.json, bot.wasm, the avatar and README/LICENSE) and
// builds the .covebot. When the manifest has code and the directory has no bot.wasm but has a go.mod, the Go package
// in it is compiled first. key, when set, signs the package.
func PackDir(ctx context.Context, dir string, key ed25519.PrivateKey) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(dir, FileManifest))
	if err != nil {
		return nil, err
	}
	m, err := ParseManifest(raw)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{FileManifest: raw}
	add := func(name string, required bool) error {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		switch {
		case err == nil:
			files[name] = b
		case required || !errors.Is(err, os.ErrNotExist):
			return err
		}
		return nil
	}
	if m.HasRules() {
		if err := add(FileRules, true); err != nil {
			return nil, err
		}
	}
	if m.Avatar != "" {
		if err := add(m.Avatar, true); err != nil {
			return nil, err
		}
	}
	for name := range allowedExtra {
		if err := add(name, false); err != nil {
			return nil, err
		}
	}
	if m.HasCode() {
		if err := add(FileWasm, false); err != nil {
			return nil, err
		}
		if _, ok := files[FileWasm]; !ok {
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
				return nil, fmt.Errorf("%s has no %s and no go.mod to build it from", dir, FileWasm)
			}
			if files[FileWasm], err = BuildWasm(ctx, dir); err != nil {
				return nil, err
			}
		}
	}
	return Pack(files, key)
}
