# Windows installer (source only)

This folder holds the source for a Windows installer of the remake. It
does **not** include the original Ascendancy game, any `.COB` files,
any built `.exe`, or any voice-over audio.

The installer looks first for an installed copy of Ascendancy. If it
cannot find one, it can use a CD or a disc image (`.iso`, `.bin`/`.cue`,
`.img` or `.mdf`). It copies `ASCEND00.COB`, `ASCEND01.COB` and
`ASCEND02.COB` into the remake's own folder, so the disc is not needed
after setup.

## What to put in `payload/`

Build these yourself; do not commit them:

- `payload/aiscendancy.exe` — the remake, built with
  `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o installer/payload/aiscendancy.exe ./cmd/aiscendancy`
- `payload/LICENSE.txt` — a copy of the repository's `LICENSE`
- `payload/README.txt` — a short note for players (you can write one)
- `payload/README-upstream.md` — optional; a copy of the repository README

Optionally, if you have your own introduction voice-over, you may add
`payload/voiceover/intro_vo.ogg`. The installer includes it only when
that file is present. Do not commit the audio.

## Build

1. Build the remake into `payload/` as above.
2. Build the helper (a small Go program, no original data inside it):

   ```bash
   CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o extract-cobs.exe ./extract-cobs
   ```

3. Compile `setup.nsi` with [NSIS](https://nsis.sourceforge.io/). The
   script expects `extract-cobs.exe` next to `setup.nsi`, and the files
   listed above under `payload/`.

`extract-cobs` can also be run on its own:

```text
extract-cobs --src PATH --dst DIR
```

`PATH` may be an installed folder, a drive letter, or a disc image.
