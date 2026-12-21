// Command gifpack-build checks the GIF packs under packs/ and writes their
// release archives, or adds a GIF to a pack.
//
//	go run ./cmd/gifpack-build [-o dist] [-no-probe] [pack_id...]
//	go run ./cmd/gifpack-build add -pack owpengram-gifs -category Love -title "Big Hug" [-id big-hug] hug.gif
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/owpengram/owpengram-gifpacks/internal/format"
	"github.com/owpengram/owpengram-gifpacks/internal/pack"
)

const packsDir = "packs"

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == "add" {
		err = add(os.Args[2:])
	} else {
		err = build(os.Args[1:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "[ERROR]", err)
		os.Exit(1)
	}
}

func build(args []string) error {
	fs := flag.NewFlagSet("gifpack-build", flag.ExitOnError)
	out := fs.String("o", "dist", "output folder for the archives")
	noProbe := fs.Bool("no-probe", false, "skip the ffprobe media checks")
	_ = fs.Parse(args)
	ids := fs.Args()
	if len(ids) == 0 {
		entries, err := os.ReadDir(packsDir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.IsDir() {
				ids = append(ids, e.Name())
			}
		}
	}
	var probe pack.Prober
	if !*noProbe {
		if probe = pack.FFprobe(); probe == nil {
			return errors.New("ffprobe is not on PATH (install ffmpeg, or pass -no-probe to skip the media checks)")
		}
	}
	for _, id := range ids {
		dir := filepath.Join(packsDir, id)
		m, err := pack.Check(dir, probe)
		if err != nil {
			return err
		}
		if m.PackID != id {
			return fmt.Errorf("folder %s holds pack_id %q: name the folder after the pack", dir, m.PackID)
		}
		archive, err := pack.Export(dir, *out)
		if err != nil {
			return err
		}
		info, _ := os.Stat(archive)
		fmt.Printf("[ok] %s v%d: %d gifs -> %s (%.1f MB)\n", m.PackID, m.Version, len(m.Gifs), archive, float64(info.Size())/(1<<20))
	}
	return nil
}

var nonID = regexp.MustCompile(`[^a-z0-9]+`)

// add converts a GIF (or MP4) to the canonical silent H.264 MP4 the server
// stores, and appends it to the pack's pack.json. Bump the version yourself.
func add(args []string) error {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	packID := fs.String("pack", "", "pack id (folder under packs/)")
	title := fs.String("title", "", "GIF title")
	category := fs.String("category", "", "one of "+strings.Join(format.Categories, ", "))
	id := fs.String("id", "", "GIF id (default: from the file name)")
	_ = fs.Parse(args)
	if *packID == "" || *title == "" || fs.NArg() != 1 {
		return errors.New("usage: add -pack ID -title TITLE -category CATEGORY [-id ID] FILE")
	}
	if !format.ValidCategory(*category) {
		return fmt.Errorf("category %q is not one of %s", *category, strings.Join(format.Categories, ", "))
	}
	src := fs.Arg(0)
	if *id == "" {
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(src), filepath.Ext(src)))
		*id = strings.Trim(nonID.ReplaceAllString(base, "-"), "-")
	}
	dir := filepath.Join(packsDir, *packID)
	raw, err := os.ReadFile(filepath.Join(dir, format.ManifestFile))
	if err != nil {
		return err
	}
	m, err := format.Parse(raw)
	if err != nil {
		return err
	}
	file := "gifs/" + *id + ".mp4"
	dst := filepath.Join(dir, filepath.FromSlash(file))
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("%s already exists", dst)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-i", src,
		"-map", "0:v:0", "-an", "-vf", "scale=ceil(iw/2)*2:ceil(ih/2)*2:flags=lanczos",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "23", "-pix_fmt", "yuv420p",
		"-movflags", "+faststart", dst)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg: %w", err)
	}
	if info, err := os.Stat(dst); err != nil {
		return err
	} else if err := format.CheckFileSize(file, info.Size()); err != nil {
		_ = os.Remove(dst)
		return err
	}
	probe := pack.FFprobe()
	if probe == nil {
		return errors.New("ffprobe is not on PATH")
	}
	p, err := probe(dst)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	m.Gifs = append(m.Gifs, format.Gif{
		ID: *id, Title: *title, Category: *category, File: file, SHA256: hex.EncodeToString(sum[:]),
		Width: p.Width, Height: p.Height, Duration: float64(int(p.Duration*1000+0.5)) / 1000,
	})
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return err
	}
	if _, err := format.Parse(buf.Bytes()); err != nil {
		_ = os.Remove(dst)
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, format.ManifestFile), buf.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Printf("[ok] added %s (%dx%d, %.2fs) to %s -- bump \"version\" before releasing\n", *id, p.Width, p.Height, p.Duration, *packID)
	return nil
}
