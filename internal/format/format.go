// Package format is this repository's copy of the GIF pack manifest the
// server parses (owpengram-server internal/app/gifpack, specified in its
// docs/gif-packs.md). Keep the two in step when the format changes.
package format

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Version is the manifest "format" the server reads.
const Version = 1

// ManifestFile is the manifest's name at the root of a pack.
const ManifestFile = "pack.json"

// Limits the server enforces.
const (
	MaxGifs     = 10000
	MaxTitleLen = 128
)

// MaxFileSize is the largest GIF file (MP4) a pack may carry: 50 MB. It is
// the server's gifpack.MaxFileSize (= its admin-panel upload limit); the
// server refuses a whole pack that breaks it. The checker (go test) and
// gifpack-build add enforce it here, so an oversized file never reaches a
// release.
const MaxFileSize = 50 << 20

// CheckFileSize reports a pack file over MaxFileSize, naming it and the limit.
func CheckFileSize(file string, size int64) error {
	if size <= MaxFileSize {
		return nil
	}
	return fmt.Errorf("%s is %.1f MB, over the %d MB limit for a pack GIF (lower its frame rate or size and re-encode)",
		file, float64(size)/(1<<20), MaxFileSize>>20)
}

// Categories are the GIF picker's emoji groups (the server's
// internal/seed/catalog/emoji_groups.json titles), in picker order.
var Categories = []string{
	"Love", "Approval", "Disapproval", "Cheers", "Laughter",
	"Astonishment", "Sadness", "Anger", "Neutral", "Doubt", "Silly",
}

// Manifest is a pack.json.
type Manifest struct {
	Format      int    `json:"format"`
	PackID      string `json:"pack_id"`
	Name        string `json:"name"`
	Version     int    `json:"version"`
	Author      string `json:"author,omitempty"`
	Description string `json:"description,omitempty"`
	Gifs        []Gif  `json:"gifs"`
}

// Gif is one GIF of a pack, listed in picker order.
type Gif struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Category string  `json:"category"`
	File     string  `json:"file"`
	SHA256   string  `json:"sha256"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Duration float64 `json:"duration"`
	Enabled  *bool   `json:"enabled,omitempty"`
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Parse decodes and validates a pack.json with the server's rules.
func Parse(data []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("parse pack.json: %w", err)
	}
	if m.Format != Version {
		return Manifest{}, fmt.Errorf("format %d is not supported (want %d)", m.Format, Version)
	}
	if !idPattern.MatchString(m.PackID) {
		return Manifest{}, fmt.Errorf("pack_id %q must be 1-64 chars of a-z, 0-9, '-', '_'", m.PackID)
	}
	if strings.TrimSpace(m.Name) == "" {
		return Manifest{}, fmt.Errorf("name is required")
	}
	if m.Version < 1 {
		return Manifest{}, fmt.Errorf("version must be >= 1")
	}
	if len(m.Gifs) == 0 || len(m.Gifs) > MaxGifs {
		return Manifest{}, fmt.Errorf("a pack holds 1-%d gifs, this one %d", MaxGifs, len(m.Gifs))
	}
	ids, files, digests := map[string]bool{}, map[string]bool{}, map[string]string{}
	for i, g := range m.Gifs {
		if !idPattern.MatchString(g.ID) {
			return Manifest{}, fmt.Errorf("gifs[%d]: id %q must be 1-64 chars of a-z, 0-9, '-', '_'", i, g.ID)
		}
		if ids[g.ID] {
			return Manifest{}, fmt.Errorf("gifs[%d]: duplicate id %q", i, g.ID)
		}
		ids[g.ID] = true
		title := strings.TrimSpace(g.Title)
		if title == "" || len(title) > MaxTitleLen {
			return Manifest{}, fmt.Errorf("gif %q: title must be 1-%d bytes", g.ID, MaxTitleLen)
		}
		if !ValidCategory(g.Category) {
			return Manifest{}, fmt.Errorf("gif %q: category %q is not one of %s", g.ID, g.Category, strings.Join(Categories, ", "))
		}
		clean := path.Clean(g.File)
		if g.File == "" || strings.ContainsAny(g.File, "\\:") || strings.HasPrefix(g.File, "/") ||
			clean == "." || strings.HasPrefix(clean, "../") || clean == ".." {
			return Manifest{}, fmt.Errorf("gif %q: file %q must be a relative path inside the pack", g.ID, g.File)
		}
		if !strings.EqualFold(path.Ext(clean), ".mp4") {
			return Manifest{}, fmt.Errorf("gif %q: file %q must be an .mp4", g.ID, g.File)
		}
		if files[clean] {
			return Manifest{}, fmt.Errorf("gif %q: file %q listed twice", g.ID, g.File)
		}
		files[clean] = true
		if !sha256Pattern.MatchString(g.SHA256) {
			return Manifest{}, fmt.Errorf("gif %q: sha256 must be 64 lowercase hex characters", g.ID)
		}
		if other, dup := digests[g.SHA256]; dup {
			return Manifest{}, fmt.Errorf("gif %q: same file content as gif %q", g.ID, other)
		}
		digests[g.SHA256] = g.ID
		if g.Width <= 0 || g.Height <= 0 || g.Width > 4096 || g.Height > 4096 {
			return Manifest{}, fmt.Errorf("gif %q: width and height must be 1-4096", g.ID)
		}
		if g.Duration <= 0 || g.Duration > 600 {
			return Manifest{}, fmt.Errorf("gif %q: duration must be in (0, 600] seconds", g.ID)
		}
	}
	return m, nil
}

// ValidCategory reports whether c is one of Categories.
func ValidCategory(c string) bool {
	for _, x := range Categories {
		if x == c {
			return true
		}
	}
	return false
}
