package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// exportSession is a chat export being written to disk in chunks, so a big ZIP never has to cross the web bridge
// (or sit in memory) as one base64 string. The data goes to a ".part" file that is renamed when the export is done.
type exportSession struct {
	file *os.File
	dir  string
	name string
}

var (
	exportMu       sync.Mutex
	exportSessions = map[string]*exportSession{}
)

// maxOpenExports bounds how many exports can be in flight; the argument comes from the web layer.
const maxOpenExports = 4

// BeginExport starts a chunked save into <Downloads>/Cove and returns an id for AppendExport, EndExport and AbortExport.
func (a *App) BeginExport(filename string) (string, error) {
	exportMu.Lock()
	defer exportMu.Unlock()
	if len(exportSessions) >= maxOpenExports {
		return "", fmt.Errorf("too many exports in progress")
	}
	dir := filepath.Join(downloadsDir(), "Cove")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(raw[:])
	f, err := os.OpenFile(filepath.Join(dir, ".export-"+id+".part"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	exportSessions[id] = &exportSession{file: f, dir: dir, name: sanitizeFilename(filename)}
	return id, nil
}

// AppendExport writes one base64 chunk to the export.
func (a *App) AppendExport(id string, base64Data string) error {
	exportMu.Lock()
	s := exportSessions[id]
	exportMu.Unlock()
	if s == nil {
		return fmt.Errorf("unknown export")
	}
	data, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return err
	}
	_, err = s.file.Write(data)
	return err
}

// EndExport finishes the export: the part file becomes <Downloads>/Cove/<name> (never overwriting an earlier file)
// and the final path is returned.
func (a *App) EndExport(id string) (string, error) {
	exportMu.Lock()
	s := exportSessions[id]
	delete(exportSessions, id)
	exportMu.Unlock()
	if s == nil {
		return "", fmt.Errorf("unknown export")
	}
	part := s.file.Name()
	if err := s.file.Close(); err != nil {
		_ = os.Remove(part)
		return "", err
	}
	final := uniquePath(s.dir, s.name)
	if err := os.Rename(part, final); err != nil {
		_ = os.Remove(part)
		return "", err
	}
	return final, nil
}

// AbortExport throws an unfinished export away.
func (a *App) AbortExport(id string) error {
	exportMu.Lock()
	s := exportSessions[id]
	delete(exportSessions, id)
	exportMu.Unlock()
	if s == nil {
		return nil
	}
	part := s.file.Name()
	_ = s.file.Close()
	return os.Remove(part)
}
