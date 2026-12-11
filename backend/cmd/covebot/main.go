// Command covebot builds, checks and signs Cove bot packages (.covebot).
//
//	covebot build <dir> [-o file] [-key private.key]   compile (Go bots) and pack a bot directory
//	covebot pack  <dir> [-o file] [-key private.key]   pack a directory that already holds bot.wasm
//	covebot check <file.covebot> [-public base64]      validate a package the way a server does
//	covebot keygen <private.key>                       make a signing key; prints the public key
//
// See docs/design/bot-packages.md.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/marketplace"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "build", "pack":
		err = build(os.Args[2:])
	case "check":
		err = check(os.Args[2:])
	case "keygen":
		err = keygen(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "covebot:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: covebot build|pack <dir> [-o out.covebot] [-key private.key] | check <file> [-public base64] | keygen <file>")
	os.Exit(2)
}

func build(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	out := fs.String("o", "", "output file (default <dir name>.covebot next to the directory)")
	keyFile := fs.String("key", "", "ed25519 private key file from `covebot keygen`, to sign the package")
	dir, rest := splitArgs(args)
	if err := fs.Parse(rest); err != nil || dir == "" {
		usage()
	}
	var key ed25519.PrivateKey
	if *keyFile != "" {
		b, err := os.ReadFile(*keyFile)
		if err != nil {
			return err
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
		if err != nil || len(raw) != ed25519.PrivateKeySize {
			return fmt.Errorf("%s is not a covebot private key", *keyFile)
		}
		key = ed25519.PrivateKey(raw)
	}
	data, err := botpkg.PackDir(context.Background(), dir, key)
	if err != nil {
		return err
	}
	// Read it back with the server's own checks, so a package that would be refused is never handed out.
	pkg, err := botpkg.Read(data, botpkg.Options{Limits: botpkg.DefaultLimits(32)})
	if err != nil {
		return err
	}
	name := *out
	if name == "" {
		abs, _ := filepath.Abs(dir)
		name = filepath.Join(filepath.Dir(abs), filepath.Base(abs)+".covebot")
	}
	if err := os.WriteFile(name, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s  %s %s (%s), %d KB\n", name, pkg.Manifest.ID, pkg.Manifest.Version, pkg.Manifest.Kind, len(data)>>10)
	return nil
}

// splitArgs lets the directory come before the flags (`covebot build ./bot -o x`), which flag.Parse does not.
func splitArgs(args []string) (dir string, rest []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if !strings.Contains(a, "=") {
				i++ // every flag here takes a value
			}
			continue
		}
		return a, append(append([]string{}, args[:i]...), args[i+1:]...)
	}
	return "", args
}

func check(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	public := fs.String("public", "", "ed25519 public key (base64) to verify the signature with")
	file, rest := splitArgs(args)
	if err := fs.Parse(rest); err != nil || file == "" {
		usage()
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	opt := botpkg.Options{Limits: botpkg.DefaultLimits(32)}
	if *public != "" {
		if opt.PublicKey, err = marketplace.ParsePublicKey(*public); err != nil {
			return err
		}
	}
	pkg, err := botpkg.Read(data, opt)
	if err != nil {
		return err
	}
	m := pkg.Manifest
	fmt.Printf("%s %s (%s) by %s\n", m.ID, m.Version, m.Kind, m.Author)
	fmt.Printf("  events:  %s\n  actions: %s\n", strings.Join(m.Permissions.Events, ", "), strings.Join(m.Permissions.Actions, ", "))
	if m.Permissions.Network != nil {
		fmt.Printf("  network: %s\n", strings.Join(m.Permissions.Network.Allow, ", "))
	}
	fmt.Printf("  checksums: %v  signature: present=%v valid=%v\n", pkg.Checksummed, pkg.SignaturePresent, pkg.Signed)
	return nil
}

func keygen(args []string) error {
	if len(args) != 1 {
		usage()
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(args[0], []byte(base64.StdEncoding.EncodeToString(priv)+"\n"), 0o600); err != nil {
		return err
	}
	fmt.Println("public key (for bots.uploads.public_key):", base64.StdEncoding.EncodeToString(pub))
	return nil
}
