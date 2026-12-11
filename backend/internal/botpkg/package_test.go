package botpkg

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const rulesManifest = `{"schema":1,"id":"test.rules.hello","name":"Hello","version":"1.0.0","description":"Says hello.","author":"Test","kind":"rules"}`
const rulesJSON = `{"kind":"commands","definition":{"commands":[{"name":"hello","description":"Say hello","reply":"Hi"}]}}`

func goodFiles() map[string][]byte {
	return map[string][]byte{FileManifest: []byte(rulesManifest), FileRules: []byte(rulesJSON)}
}

func mustPack(t *testing.T, files map[string][]byte, key ed25519.PrivateKey) []byte {
	t.Helper()
	data, err := Pack(files, key)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if !IsError(err, code) {
		t.Fatalf("err = %v, want code %q", err, code)
	}
}

// rawZip builds a zip without Pack's safety, so a test can make hostile ones.
func rawZip(t *testing.T, entries ...[2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e[0])
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(e[1]))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRead_ValidRulesPackage(t *testing.T) {
	pkg, err := Read(mustPack(t, goodFiles(), nil), Options{Limits: DefaultLimits(8)})
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Manifest.ID != "test.rules.hello" || pkg.Rules == nil || !pkg.Checksummed || pkg.Signed {
		t.Fatalf("package = %+v", pkg)
	}
}

func TestRead_ZipSlipAndUnsafeNames(t *testing.T) {
	for _, name := range []string{"../manifest.json", "a/../../x", "/etc/passwd", `..\evil`, "C:/x", "dir/file", "a\x00b", "./manifest.json"} {
		_, err := Read(rawZip(t, [2]string{name, "x"}, [2]string{FileManifest, rulesManifest}), Options{Limits: DefaultLimits(8)})
		if err == nil {
			t.Errorf("%q was accepted", name)
		}
	}
	_, err := Read(rawZip(t, [2]string{"../manifest.json", rulesManifest}), Options{Limits: DefaultLimits(8)})
	wantCode(t, err, CodeUnsafePath)
}

func TestRead_ZipBomb(t *testing.T) {
	// 40 MB of zeros compresses to about 40 KB: far beyond what a rules file may be, and beyond the ratio limit.
	bomb := strings.Repeat("\x00", 40<<20)
	_, err := Read(rawZip(t, [2]string{FileManifest, rulesManifest}, [2]string{FileRules, bomb}), Options{Limits: DefaultLimits(8)})
	if err == nil {
		t.Fatal("a zip bomb was accepted")
	}
	if !IsError(err, CodeZipBomb) && !IsError(err, CodeTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func TestRead_TooManyFilesAndTooLarge(t *testing.T) {
	var entries [][2]string
	entries = append(entries, [2]string{FileManifest, rulesManifest})
	for i := 0; i < 40; i++ {
		entries = append(entries, [2]string{"f" + string(rune('a'+i%26)) + string(rune('a'+i/26)), "x"})
	}
	_, err := Read(rawZip(t, entries...), Options{Limits: DefaultLimits(8)})
	wantCode(t, err, CodeTooManyFiles)

	_, err = Read(mustPack(t, goodFiles(), nil), Options{Limits: ReadLimits{MaxPackageBytes: 100, MaxUncompressedBytes: 1 << 20, MaxFiles: 16}})
	wantCode(t, err, CodeTooLarge)
	_, err = Read([]byte("not a zip at all"), Options{Limits: DefaultLimits(8)})
	wantCode(t, err, CodeBadZip)
}

func TestRead_ManifestSchemaViolations(t *testing.T) {
	cases := map[string]string{
		"unknown field":      `{"schema":1,"id":"a.b","name":"x","version":"1.0.0","description":"d","author":"a","kind":"rules","evil":true}`,
		"bad id":             `{"schema":1,"id":"NOT VALID","name":"x","version":"1.0.0","description":"d","author":"a","kind":"rules"}`,
		"bad version":        `{"schema":1,"id":"a.b","name":"x","version":"one","description":"d","author":"a","kind":"rules"}`,
		"unknown kind":       `{"schema":1,"id":"a.b","name":"x","version":"1.0.0","description":"d","author":"a","kind":"exe"}`,
		"missing name":       `{"schema":1,"id":"a.b","version":"1.0.0","description":"d","author":"a","kind":"rules"}`,
		"wrong schema":       `{"schema":2,"id":"a.b","name":"x","version":"1.0.0","description":"d","author":"a","kind":"rules"}`,
		"rules ask for perm": `{"schema":1,"id":"a.b","name":"x","version":"1.0.0","description":"d","author":"a","kind":"rules","permissions":{"events":["messages"]}}`,
		"not json":           `{`,
		"trailing data":      rulesManifest + `{}`,
	}
	for name, m := range cases {
		files := goodFiles()
		files[FileManifest] = []byte(m)
		data, err := Pack(files, nil)
		if err == nil {
			_, err = Read(data, Options{Limits: DefaultLimits(8)})
		}
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestRead_CodePermissionsAreValidated(t *testing.T) {
	wasm := []byte("\x00asm\x01\x00\x00\x00")
	good := `{"schema":1,"id":"a.b","name":"x","version":"1.0.0","description":"d","author":"a","kind":"wasm","permissions":{"events":["commands"],"actions":["send_message"],"network":{"allow":["api.example.com"]}}}`
	if _, err := Read(mustPack(t, map[string][]byte{FileManifest: []byte(good), FileWasm: wasm}, nil), Options{Limits: DefaultLimits(8)}); err != nil {
		t.Fatalf("good code package: %v", err)
	}
	for name, perm := range map[string]string{
		"unknown event":  `{"events":["everything"]}`,
		"unknown action": `{"actions":["ban_everyone"]}`,
		"ip as host":     `{"network":{"allow":["10.0.0.1"]}}`,
		"wildcard host":  `{"network":{"allow":["*"]}}`,
		"url as host":    `{"network":{"allow":["https://api.example.com/x"]}}`,
	} {
		m := strings.Replace(good, `"permissions":{"events":["commands"],"actions":["send_message"],"network":{"allow":["api.example.com"]}}`, `"permissions":`+perm, 1)
		data, err := Pack(map[string][]byte{FileManifest: []byte(m), FileWasm: wasm}, nil)
		if err == nil {
			_, err = Read(data, Options{Limits: DefaultLimits(8)})
		}
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Code that is not WebAssembly.
	_, err := Read(mustPack(t, map[string][]byte{FileManifest: []byte(good), FileWasm: []byte("MZ this is an exe")}, nil), Options{Limits: DefaultLimits(8)})
	wantCode(t, err, CodeWasmInvalid)
}

func TestRead_ChecksumsAndSignature(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	signed := mustPack(t, goodFiles(), priv)

	pkg, err := Read(signed, Options{Limits: DefaultLimits(8), PublicKey: pub, RequireSignature: true})
	if err != nil || !pkg.Signed {
		t.Fatalf("signed package: %v signed=%v", err, pkg != nil && pkg.Signed)
	}
	_, err = Read(signed, Options{Limits: DefaultLimits(8), PublicKey: otherPub, RequireSignature: true})
	wantCode(t, err, CodeBadSignature)
	_, err = Read(mustPack(t, goodFiles(), nil), Options{Limits: DefaultLimits(8), PublicKey: pub, RequireSignature: true})
	wantCode(t, err, CodeUnsigned)

	// Tamper with a file after checksums were made.
	zr, _ := zip.NewReader(bytes.NewReader(signed), int64(len(signed)))
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range zr.File {
		rc, _ := f.Open()
		var b bytes.Buffer
		_, _ = b.ReadFrom(rc)
		_ = rc.Close()
		body := b.Bytes()
		if f.Name == FileRules {
			body = bytes.Replace(body, []byte(`"Hi"`), []byte(`"Ho"`), 1)
		}
		w, _ := zw.Create(f.Name)
		_, _ = w.Write(body)
	}
	_ = zw.Close()
	_, err = Read(buf.Bytes(), Options{Limits: DefaultLimits(8)})
	wantCode(t, err, CodeChecksumMismatch)
}

func TestPublicKeyEncoding(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	if len(base64.StdEncoding.EncodeToString(pub)) != 44 {
		t.Fatal("unexpected key encoding")
	}
}

// The JSON Schema is for authors' editors; the Go decoder is what the server enforces. They must list the same fields.
func TestSchemaMatchesManifestStruct(t *testing.T) {
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
		Defs       map[string]struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(ManifestSchema, &schema); err != nil {
		t.Fatalf("the embedded schema is not JSON: %v", err)
	}
	fields := func(v any) []string {
		var out []string
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			if f.Anonymous {
				out = append(out, jsonNames(f.Type)...)
				continue
			}
			if tag := strings.Split(f.Tag.Get("json"), ",")[0]; tag != "" && tag != "-" {
				out = append(out, tag)
			}
		}
		sort.Strings(out)
		return out
	}
	keys := func(m map[string]json.RawMessage) []string {
		var out []string
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	if got, want := keys(schema.Properties), fields(Manifest{}); !reflect.DeepEqual(got, want) {
		t.Fatalf("schema properties %v, struct fields %v", got, want)
	}
}

func jsonNames(rt reflect.Type) []string {
	var out []string
	for i := 0; i < rt.NumField(); i++ {
		if tag := strings.Split(rt.Field(i).Tag.Get("json"), ",")[0]; tag != "" && tag != "-" {
			out = append(out, tag)
		}
	}
	return out
}
