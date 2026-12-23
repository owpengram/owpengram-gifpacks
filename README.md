# OwpenGram GIF packs

The GIF packs for [OwpenGram](https://github.com/owpengram) servers: the GIFs
the GIF picker shows (trending and the emotion categories Love, Approval,
... Silly), with every GIF's category written down in the pack. A server
imports a pack from its `TELESRV_GIF_PACKS_DIR` folder; nothing here runs on a
server.

| Pack | GIFs | Size |
|---|---|---|
| `owpengram-gifs` | 388 | ~101 MB |

`owpengram-gifs` v1 is the GIF catalog of the public server as it was on
2026-12-21, categories unchanged (the two GIFs that were in the catalog twice
under different titles are in the pack once). v2 adds the five GIFs the old
seed folder could never import because their GIF files were over 50 MB
(re-encoded to MP4 they are 1-4 MB): Calm Pilot (Neutral), Airplane Face
(Astonishment), Need To Be Liked (Doubt), Cat V Faucet and Squirrel Dog Nut
(Silly).

| Category | GIFs |
|---|---|
| Love | 46 |
| Approval | 11 |
| Disapproval | 87 |
| Cheers | 70 |
| Laughter | 35 |
| Astonishment | 31 |
| Sadness | 21 |
| Anger | 58 |
| Neutral | 7 |
| Doubt | 10 |
| Silly | 12 |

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
* **Every file is at most 50 MB** (`format.MaxFileSize`, the server's
  `gifpack.MaxFileSize`). The checker and `gifpack-build add` refuse a bigger
  file, and a server refuses a whole pack that carries one.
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

`add` refuses a result over 50 MB; for a long or large source lower its
frame rate or size first, e.g.
`ffmpeg -i big.gif -vf "fps=15,scale='min(480,iw)':-2" small.gif`.

Recategorise, retitle, reorder or remove a GIF by editing `pack.json` (and
deleting its file when it is removed). Then bump `version` and build.

## Install on a server

1. Download `<pack_id>-v<version>.zip` from this repository's
   [releases](https://github.com/owpengram/owpengram-gifpacks/releases/latest).
2. In the admin panel open **GIFs → Packs**, choose **Upload pack** and drop
   the zip. The server checks it and shows a dry run with a preview of the
   GIFs; nothing changes until you confirm **Import pack**.

Or copy the zip (or the unpacked folder) into the server's
`TELESRV_GIF_PACKS_DIR` (default `data/gif-packs`) and restart it, or press
**Rescan folder** on the same tab. Remove the older zip of the same pack (the
server only uses the highest version anyway). On import:

* the same version is skipped (one `pack.json` read);
* a newer version upgrades the catalog in place: new GIFs added, changed
  ones updated, removed ones dropped from the catalog;
* a GIF whose content the server already has reuses that document, so GIFs
  people saved stay the same file -- this is also how a server whose catalog
  predates packs adopts this pack without duplicating anything.

## Where the GIFs come from

The GIFs are reaction GIFs from a public GitHub collection that the public
server's catalog was seeded from; the copyright of each GIF stays with its
authors.

## Part of the OwpenGram project

- 🚀 [Server](https://github.com/owpengram/owpengram-server)
- 💻 [Desktop client](https://github.com/owpengram/owpengram-desktop-client)
- 🤖 [Android client](https://github.com/owpengram/owpengram-android-client)
- 📱 [iPhone client](https://github.com/owpengram/owpengram-ios)
- 🌐 [Web client](https://github.com/owpengram/owpengram-web-client)
- 🎁 [Gift packs](https://github.com/owpengram/owpengram-giftpacks) ·
  [Sticker packs](https://github.com/owpengram/owpengram-stickerpacks) ·
  [Emoji packs](https://github.com/owpengram/owpengram-emojipacks)

## Licence

The code in this repository (`cmd/`, `internal/`, build scripts) is licensed
under the Apache License 2.0, see [LICENSE](LICENSE). It does not cover the
GIFs themselves (see above).
