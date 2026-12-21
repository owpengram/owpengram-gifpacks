// Package pack checks a GIF pack folder (packs/<pack_id>) against its
// pack.json and writes the release archive the server imports.
package pack

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/owpengram/owpengram-gifpacks/internal/format"
)

// Load reads and validates dir/pack.json.
func Load(dir string) (format.Manifest, []byte, error) {
	raw, err := os.ReadFile(filepath.Join(dir, format.ManifestFile))
	if err != nil {
		return format.Manifest{}, nil, err
	}
	m, err := format.Parse(raw)
	if err != nil {
		return format.Manifest{}, nil, fmt.Errorf("%s: %w", filepath.Base(dir), err)
	}
	return m, raw, nil
}

// Probe is what ffprobe says about one MP4.
type Probe struct {
	Codec    string
	Width    int
	Height   int
	Duration float64
	Audio    bool
}

// Prober inspects an MP4 file; nil skips the media checks.
type Prober func(file string) (Probe, error)

// FFprobe returns a Prober backed by ffprobe on PATH, or nil when there is none.
func FFprobe() Prober {
	bin, err := exec.LookPath("ffprobe")
	if err != nil {
		return nil
	}
	return func(file string) (Probe, error) {
		out, err := exec.Command(bin, "-v", "error", "-show_entries",
			"stream=codec_type,codec_name,width,height,duration:format=duration", "-of", "json", file).Output()
		if err != nil {
			return Probe{}, fmt.Errorf("ffprobe %s: %w", filepath.Base(file), err)
		}
		var r struct {
			Streams []struct {
				CodecType string `json:"codec_type"`
				CodecName string `json:"codec_name"`
				Width     int    `json:"width"`
				Height    int    `json:"height"`
				Duration  string `json:"duration"`
			} `json:"streams"`
			Format struct {
				Duration string `json:"duration"`
			} `json:"format"`
		}
		if err := json.Unmarshal(out, &r); err != nil {
			return Probe{}, err
		}
		var p Probe
		for _, s := range r.Streams {
			switch s.CodecType {
			case "video":
				if p.Codec == "" {
					p.Codec, p.Width, p.Height = s.CodecName, s.Width, s.Height
					p.Duration, _ = strconv.ParseFloat(s.Duration, 64)
				}
			case "audio":
				p.Audio = true
			}
		}
		if p.Duration <= 0 {
			p.Duration, _ = strconv.ParseFloat(r.Format.Duration, 64)
		}
		return p, nil
	}
}

// Check verifies every file of the pack in dir: present, within the size
// limit, an MP4, matching its sha256, and -- when probe is set -- silent
// H.264 with the manifest's size and duration. Files in the folder that the
// manifest does not list are reported too (they would not reach the archive).
func Check(dir string, probe Prober) (format.Manifest, error) {
	m, _, err := Load(dir)
	if err != nil {
		return m, err
	}
	var problems []string
	listed := map[string]bool{format.ManifestFile: true}
	for _, g := range m.Gifs {
		rel := path.Clean(g.File)
		listed[rel] = true
		full := filepath.Join(dir, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil {
			problems = append(problems, fmt.Sprintf("gif %q: %v", g.ID, err))
			continue
		}
		if err := format.CheckFileSize(g.File, info.Size()); err != nil {
			problems = append(problems, fmt.Sprintf("gif %q: %v", g.ID, err))
			continue // not read: it could be anything up to gigabytes
		}
		data, err := os.ReadFile(full)
		if err != nil {
			problems = append(problems, fmt.Sprintf("gif %q: %v", g.ID, err))
			continue
		}
		if len(data) < 12 || string(data[4:8]) != "ftyp" {
			problems = append(problems, fmt.Sprintf("gif %q: %s is not an MP4", g.ID, g.File))
			continue
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != g.SHA256 {
			problems = append(problems, fmt.Sprintf("gif %q: sha256 is %s, pack.json says %s", g.ID, got, g.SHA256))
		}
		if probe == nil {
			continue
		}
		p, err := probe(full)
		if err != nil {
			problems = append(problems, fmt.Sprintf("gif %q: %v", g.ID, err))
			continue
		}
		switch {
		case p.Codec != "h264":
			problems = append(problems, fmt.Sprintf("gif %q: codec %q, want h264", g.ID, p.Codec))
		case p.Audio:
			problems = append(problems, fmt.Sprintf("gif %q: has an audio track", g.ID))
		case p.Width != g.Width || p.Height != g.Height:
			problems = append(problems, fmt.Sprintf("gif %q: video is %dx%d, pack.json says %dx%d", g.ID, p.Width, p.Height, g.Width, g.Height))
		case math.Abs(p.Duration-g.Duration) > 0.5:
			problems = append(problems, fmt.Sprintf("gif %q: video lasts %.2fs, pack.json says %.2fs", g.ID, p.Duration, g.Duration))
		}
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if !listed[filepath.ToSlash(rel)] {
			problems = append(problems, fmt.Sprintf("%s is not listed in pack.json", filepath.ToSlash(rel)))
		}
		return nil
	})
	if len(problems) > 0 {
		return m, fmt.Errorf("%s: %d problem(s):\n  %s", m.PackID, len(problems), strings.Join(problems, "\n  "))
	}
	return m, nil
}

// zipTime is every archive entry's timestamp, so an unchanged pack exports to
// byte-identical bytes.
var zipTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// ArchiveName is the release asset name of a pack version.
func ArchiveName(m format.Manifest) string {
	return fmt.Sprintf("%s-v%d.zip", m.PackID, m.Version)
}

// Export writes the pack in dir into outDir/<pack_id>-v<version>.zip:
// pack.json first, then the listed files sorted by path. MP4s are stored, not
// deflated (they are already compressed). Call Check first.
func Export(dir, outDir string) (string, error) {
	m, raw, err := Load(dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	files := make([]string, 0, len(m.Gifs))
	for _, g := range m.Gifs {
		files = append(files, path.Clean(g.File))
	}
	sort.Strings(files)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte, method uint16) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: zipTime})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	if err := add(format.ManifestFile, raw, zip.Deflate); err != nil {
		return "", err
	}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			return "", err
		}
		if err := add(f, data, zip.Store); err != nil {
			return "", err
		}
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	out := filepath.Join(outDir, ArchiveName(m))
	return out, os.WriteFile(out, buf.Bytes(), 0o644)
}
