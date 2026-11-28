package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCanonName(t *testing.T) {
	cases := map[string]string{
		"ASCEND00.COB":     "ASCEND00.COB",
		"ascend00.cob":     "ASCEND00.COB",
		"ASCEND00.COB;1":   "ASCEND00.COB",
		"  ascend01.cob;2": "ASCEND01.COB",
	}
	for in, want := range cases {
		if got := canonName(in); got != want {
			t.Errorf("canonName(%q)=%q, want %q", in, got, want)
		}
	}
	if _, ok := isCobName("readme.txt"); ok {
		t.Fatal("readme should not be a cob")
	}
}

func TestParseMSF(t *testing.T) {
	got, err := parseMSF("00:02:00")
	if err != nil || got != 150 {
		t.Fatalf("got %d %v, want 150", got, err)
	}
}

func TestParseCue(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "game.bin")
	if err := os.WriteFile(bin, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	cue := filepath.Join(dir, "game.cue")
	body := `FILE "game.bin" BINARY
  TRACK 01 MODE1/2352
    INDEX 01 00:00:00
  TRACK 02 AUDIO
    INDEX 01 00:04:00
`
	if err := os.WriteFile(cue, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	tr, err := parseCueFile(cue)
	if err != nil {
		t.Fatal(err)
	}
	if tr.sectorSize != 2352 || tr.dataOff != 16 || !tr.isData {
		t.Fatalf("unexpected track: %+v", tr)
	}
	if tr.binPath != bin {
		t.Fatalf("bin path %q want %q", tr.binPath, bin)
	}
}

func TestFolderAndImages(t *testing.T) {
	if _, err := exec.LookPath("xorriso"); err != nil {
		t.Skip("xorriso not installed")
	}
	root := t.TempDir()
	game := filepath.Join(root, "game")
	if err := os.Mkdir(game, 0755); err != nil {
		t.Fatal(err)
	}
	contents := map[string][]byte{
		"ASCEND00.COB": []byte("zero-cob-contents-AAAA"),
		"ASCEND01.COB": []byte("one-cob-contents-BBBBBB"),
		"ASCEND02.COB": bytes.Repeat([]byte("TWO"), 4096),
	}
	for n, b := range contents {
		if err := os.WriteFile(filepath.Join(game, n), b, 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Mixed-case names in a subfolder.
	sub := filepath.Join(root, "disc", "ASCEND")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "ascend00.cob"), contents["ASCEND00.COB"], 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "Ascend01.COB"), contents["ASCEND01.COB"], 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "ASCEND02.COB;1"), contents["ASCEND02.COB"], 0644); err != nil {
		t.Fatal(err)
	}

	t.Run("folder-root", func(t *testing.T) {
		mustRoundTrip(t, game, contents)
	})
	t.Run("folder-subdir", func(t *testing.T) {
		mustRoundTrip(t, filepath.Join(root, "disc"), contents)
	})

	isoRoot := filepath.Join(root, "iso-root")
	if err := os.MkdirAll(filepath.Join(isoRoot, "ASCEND"), 0755); err != nil {
		t.Fatal(err)
	}
	for n, b := range contents {
		if err := os.WriteFile(filepath.Join(isoRoot, "ASCEND", n), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	iso := filepath.Join(root, "game.iso")
	cmd := exec.Command("xorriso", "-as", "mkisofs", "-R", "-J", "-V", "ASCEND", "-o", iso, isoRoot)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("xorriso: %v\n%s", err, out)
	}

	t.Run("iso-joliet-subdir", func(t *testing.T) {
		mustRoundTrip(t, iso, contents)
	})

	bin := filepath.Join(root, "game.bin")
	if err := wrapRaw(iso, bin, 2352, 16); err != nil {
		t.Fatal(err)
	}
	cue := filepath.Join(root, "game.cue")
	if err := os.WriteFile(cue, []byte(`FILE "game.bin" BINARY
  TRACK 01 MODE1/2352
    INDEX 01 00:00:00
`), 0644); err != nil {
		t.Fatal(err)
	}
	t.Run("bin-cue-2352", func(t *testing.T) {
		mustRoundTrip(t, cue, contents)
	})
	t.Run("bin-alone-2352", func(t *testing.T) {
		mustRoundTrip(t, bin, contents)
	})

	img2448 := filepath.Join(root, "game.img")
	if err := wrapRaw(iso, img2448, 2448, 16); err != nil {
		t.Fatal(err)
	}
	t.Run("img-2448", func(t *testing.T) {
		mustRoundTrip(t, img2448, contents)
	})

	mdf := filepath.Join(root, "game.mdf")
	if err := wrapRaw(iso, mdf, 2352, 24); err != nil {
		t.Fatal(err)
	}
	t.Run("mdf-mode2-2352", func(t *testing.T) {
		mustRoundTrip(t, mdf, contents)
	})

	t.Run("check-ok", func(t *testing.T) {
		found, err := locateCobs(iso)
		if err != nil {
			t.Fatal(err)
		}
		if err := missingCobs(found); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("missing", func(t *testing.T) {
		empty := filepath.Join(root, "empty")
		if err := os.Mkdir(empty, 0755); err != nil {
			t.Fatal(err)
		}
		_, err := locateCobs(empty)
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func mustRoundTrip(t *testing.T, src string, want map[string][]byte) {
	t.Helper()
	found, err := locateCobs(src)
	if err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := copyCobs(found, dst); err != nil {
		t.Fatal(err)
	}
	for n, b := range want {
		got, err := os.ReadFile(filepath.Join(dst, n))
		if err != nil {
			t.Fatalf("read %s: %v", n, err)
		}
		if !bytes.Equal(got, b) {
			t.Fatalf("%s: got %d bytes, want %d, mismatch", n, len(got), len(b))
		}
	}
}

// wrapRaw expands a cooked 2048-byte ISO into a raw CD image with the
// given sector size and user-data offset. Unused bytes are left zero,
// except for a standard Mode 1 sync header when dataOff is 16.
func wrapRaw(isoPath, outPath string, secSize, dataOff int) error {
	in, err := os.ReadFile(isoPath)
	if err != nil {
		return err
	}
	if len(in)%cookedSize != 0 {
		// Pad the last sector.
		pad := cookedSize - len(in)%cookedSize
		in = append(in, make([]byte, pad)...)
	}
	n := len(in) / cookedSize
	out := make([]byte, n*secSize)
	sync := []byte{0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00}
	for i := 0; i < n; i++ {
		sec := out[i*secSize : (i+1)*secSize]
		if dataOff >= 16 {
			copy(sec[0:12], sync)
			// Minutes/seconds/frames + mode. Mode 1 if dataOff==16, else 2.
			lba := i + 150
			sec[12] = binBCD(lba / (75 * 60))
			sec[13] = binBCD((lba / 75) % 60)
			sec[14] = binBCD(lba % 75)
			if dataOff == 16 {
				sec[15] = 1
			} else {
				sec[15] = 2
			}
		}
		copy(sec[dataOff:dataOff+cookedSize], in[i*cookedSize:(i+1)*cookedSize])
	}
	return os.WriteFile(outPath, out, 0644)
}

func binBCD(v int) byte {
	return byte(((v / 10) << 4) | (v % 10))
}

func TestLooksLikePVD(t *testing.T) {
	b := make([]byte, 2048)
	b[0] = 1
	copy(b[1:], []byte("CD001"))
	binary.LittleEndian.PutUint16(b[128:], 2048)
	if !looksLikePVD(b) {
		t.Fatal("should recognise a PVD")
	}
}
