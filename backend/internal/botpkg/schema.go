package botpkg

import _ "embed"

// ManifestSchema is the JSON Schema (draft 2020-12) of manifest.json, for editors and CI of bot authors. The Go
// validation in ParseManifest is the authority; a test keeps the two in step.
//
//go:embed manifest.schema.json
var ManifestSchema []byte
