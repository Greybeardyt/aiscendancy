package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func findCobsInImage(path string) (map[string]source, error) {
	r, err := openDiscImage(path)
	if err != nil {
		return nil, err
	}
	// The block reader is kept open for later copyTo calls.
	// We intentionally do not close it here; the process is short-lived.
	fs, err := openISO(r)
	if err != nil {
		r.Close()
		return nil, err
	}
	found, err := fs.findCobs()
	if err != nil {
		r.Close()
		return nil, err
	}
	return found, nil
}

func openDiscImage(path string) (blockReader, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".cue":
		t, err := parseCueFile(path)
		if err != nil {
			return nil, err
		}
		r, err := openImageFile(t.binPath, t.index01, t.sectorSize, t.dataOff)
		if err != nil && t.sectorSize > 0 {
			r, err = openImageFile(t.binPath, t.index01, 0, 0)
		}
		return r, err
	case ".iso", ".img", ".mdf", ".bin", ".nrg":
		// A .bin may have a sibling .cue that tells us the sector layout.
		if ext == ".bin" {
			cue := strings.TrimSuffix(path, filepath.Ext(path)) + ".cue"
			if _, err := os.Stat(cue); err == nil {
				t, err := parseCueFile(cue)
				if err == nil {
					return openImageFile(t.binPath, t.index01, t.sectorSize, t.dataOff)
				}
			}
		}
		return openImageFile(path, 0, 0, 0)
	default:
		// Unknown extension: still try to read it as an image.
		r, err := openImageFile(path, 0, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("please choose a folder, a CD drive, or a disc image file (.iso, .bin, .cue, .img or .mdf)")
		}
		return r, nil
	}
}
