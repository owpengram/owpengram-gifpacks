# OwpenGram GIF packs

The GIF packs for [OwpenGram](https://github.com/owpengram) servers: the GIFs
the GIF picker shows (trending and the emotion categories Love, Approval,
... Silly), with every GIF's category written down in the pack. A server
imports a pack from its `TELESRV_GIF_PACKS_DIR` folder; nothing here runs on a
server.

| Pack | GIFs | Size |
|---|---|---|
| `owpengram-gifs` | 383 | ~90 MB |

`owpengram-gifs` v1 is the GIF catalog of the public server as it was on
2026-12-21, categories unchanged (the two GIFs that were in the catalog twice
under different titles are in the pack once).

| Category | GIFs |
|---|---|
| Love | 46 |
| Approval | 11 |
| Disapproval | 87 |
| Cheers | 70 |
| Laughter | 35 |
| Astonishment | 30 |
| Sadness | 21 |
| Anger | 58 |
| Neutral | 6 |
| Doubt | 9 |
| Silly | 10 |

## Layout

```
packs/<pack_id>/pack.json        manifest (format below)
packs/<pack_id>/gifs/<id>.mp4    one silent H.264 MP4 per GIF
```

The format is specified with the server, in
[owpengram-server docs/gif-packs.md](https://github.com/owpengram/owpengram-server/blob/dev/docs/gif-packs.md).
`internal/format` holds a copy of the manifest types and rules; keep it in
step when the format changes. In short:

```json
{
  "format": 1,
  "pack_id": "owpengram-gifs",
  "name": "OwpenGram GIFs",
  "version": 1,
  "author": "OwpenGram",
  "gifs": [
    { "id": "angry-computer", "title": "Angry Computer", "category": "Anger",
      "file": "gifs/angry-computer.mp4", "sha256": "...", "width": 320, "height": 240, "duration": 2.4 }
  ]
}
```

* `gifs` are in picker order.
* `category` is one of `Love`, `Approval`, `Disapproval`, `Cheers`,
  `Laughter`, `Astonishment`, `Sadness`, `Anger`, `Neutral`, `Doubt`, `Silly`.
* `id` is the GIF's identity across versions: never reuse one for a
  different GIF.
* **Bump `version` for every change.** A server refuses a changed `pack.json`
  that keeps the version it already imported.

## Build a release asset

Needs Go and ffmpeg (ffprobe) on PATH.

```bash
./build-packs.sh                 # or build-packs.bat on Windows
./build-packs.sh owpengram-gifs  # one pack
```

It checks every pack (manifest rules, each file's sha256, and with ffprobe
that each file is silent H.264 of the size and length the manifest says),
then writes `dist/<pack_id>-v<version>.zip`. The export is deterministic: an
unchanged pack gives a byte-identical archive. Attach that zip to a GitHub
release of this repository.

## Change a pack

Add a GIF (converted to the canonical MP4 with the same ffmpeg settings the
server uses, and appended to `pack.json`):

```bash
go run ./cmd/gifpack-build add -pack owpengram-gifs -category Love -title "Big Hug" hug.gif
```

Recategorise, retitle, reorder or remove a GIF by editing `pack.json` (and
deleting its file when it is removed). Then bump `version` and build.

## Install on a server

Copy `<pack_id>-v<version>.zip` (or the unpacked folder) into the server's
`TELESRV_GIF_PACKS_DIR` (default `data/gif-packs`) and restart it, or run
**GIFs → Import packs** in the admin panel. Remove the older zip of the same
pack (the server only uses the highest version anyway). On import:

* the same version is skipped (one `pack.json` read);
* a newer version upgrades the catalog in place: new GIFs added, changed
  ones updated, removed ones dropped from the catalog;
* a GIF whose content the server already has reuses that document, so GIFs
  people saved stay the same file -- this is also how a server whose catalog
  predates packs adopts this pack without duplicating anything.

## Licence of the GIFs

The GIFs are reaction GIFs collected from the web; their copyright belongs
to their authors. Check the rights before publishing this repository or its
release assets.
