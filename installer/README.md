# Windows installer

This folder holds the source and a rebuild script for the Windows
installer of the remake. It does **not** include the original Ascendancy
game or any `.COB` files. Built `AIscendancy-Setup.exe` is not committed;
it is attached to a [GitHub Release](https://github.com/Greybeardyt/aiscendancy/releases).

The installer looks first for an installed copy of Ascendancy (typical
GOG and Steam folders, and the Windows registry). If it cannot find one,
it can use a CD or a disc image (`.iso`, `.bin`/`.cue`, `.img` or `.mdf`).
From a disc or image it copies `ASCEND00.COB`, `ASCEND01.COB` and
`ASCEND02.COB` into the remake's own folder, so the disc is not needed
after setup. A GOG or Steam install is left in place; the remake points
at it. The installer also ships the HD portraits (`hd/`) and the intro
voice-over (`voiceover/intro_vo.ogg`) from this repository.

## Rebuild

You need Go 1.24 or later and [NSIS](https://nsis.sourceforge.io/)
(Debian/Ubuntu: `sudo apt install nsis nsis-common`). From the
repository root:

```bash
./installer/build.sh
```

That writes `installer/AIscendancy-Setup.exe` (gitignored). The script
refuses to run if any original `.COB` files or raw `.wav` takes are under
`installer/`.

`extract-cobs` can also be run on its own:

```text
extract-cobs --src PATH --dst DIR
```

`PATH` may be an installed folder, a drive letter, or a disc image.
