package pack

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/owpengram/owpengram-gifpacks/internal/format"
)

// Every pack in the repository passes the format and file checks (the
// ffprobe media checks run in build-packs; here they are skipped so the test
// needs no ffmpeg).
func TestRepositoryPacksAreValid(t *testing.T) {
	root := filepath.Join("..", "..", "packs")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		m, err := Check(filepath.Join(root, e.Name()), nil)
		if err != nil {
			t.Fatal(err)
		}
		if m.PackID != e.Name() {
			t.Fatalf("folder %s holds pack_id %q", e.Name(), m.PackID)
		}
	}
}

// Export is deterministic and self-contained: pack.json plus every listed
// file, nothing else, byte-identical on a second run.
func TestExportIsDeterministic(t *testing.T) {
	root := filepath.Join("..", "..", "packs")
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		a, err := Export(dir, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		b, err := Export(dir, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		da, _ := os.ReadFile(a)
		db, _ := os.ReadFile(b)
		if !bytes.Equal(da, db) {
			t.Fatalf("%s: two exports differ", e.Name())
		}
		zr, err := zip.NewReader(bytes.NewReader(da), int64(len(da)))
		if err != nil {
			t.Fatal(err)
		}
		m, _, _ := Load(dir)
		if len(zr.File) != len(m.Gifs)+1 || zr.File[0].Name != format.ManifestFile {
			t.Fatalf("%s: archive has %d entries, first %q", e.Name(), len(zr.File), zr.File[0].Name)
		}
	}
}

// A pack file over format.MaxFileSize fails the check with an error naming
// the file and the limit, without the file being read; one of exactly the
// limit passes the size check.
func TestCheckRejectsOversizedFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "gifs"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"format":1,"pack_id":"big","name":"Big","version":1,"gifs":[` +
		`{"id":"big","title":"Big","category":"Silly","file":"gifs/big.mp4","sha256":"` + strings.Repeat("ab", 32) + `","width":2,"height":2,"duration":1}]}`
	if err := os.WriteFile(filepath.Join(dir, format.ManifestFile), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "gifs", "big.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(format.MaxFileSize + 1); err != nil { // sparse, nothing written
		t.Fatal(err)
	}
	f.Close()
	_, err = Check(dir, nil)
	if err == nil || !strings.Contains(err.Error(), "gifs/big.mp4 is 50.0 MB, over the 50 MB limit") {
		t.Fatalf("Check = %v, want the 50 MB limit error", err)
	}
	if err := format.CheckFileSize("x.mp4", format.MaxFileSize); err != nil {
		t.Fatalf("a file of exactly the limit: %v", err)
	}
}
