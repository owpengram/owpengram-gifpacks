package pack

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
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
