package main

import (
	"encoding/binary"
	"fmt"
	"unicode/utf16"
)

type isoFS struct {
	r      blockReader
	joliet bool
	root   dirRec
}

type dirRec struct {
	lba   uint32
	size  uint32
	isDir bool
	name  string
}

func openISO(r blockReader) (*isoFS, error) {
	var pvd, svd *isoFS
	for lba := uint32(16); lba < 32; lba++ {
		block, err := r.ReadBlock(lba)
		if err != nil {
			return nil, fmt.Errorf("that disc image does not look like a CD or ISO we can read")
		}
		if len(block) < 190 || string(block[1:6]) != "CD001" {
			break
		}
		switch block[0] {
		case 255:
			// Terminator.
			lba = 32
		case 1:
			fs, err := parseVolume(r, block, false)
			if err == nil {
				pvd = fs
			}
		case 2:
			// Joliet uses escape sequences %@, %C or %E at offset 88.
			if isJoliet(block) {
				fs, err := parseVolume(r, block, true)
				if err == nil {
					svd = fs
				}
			}
		}
	}
	if svd != nil {
		return svd, nil
	}
	if pvd != nil {
		return pvd, nil
	}
	return nil, fmt.Errorf("that disc image does not look like a CD or ISO we can read")
}

func isJoliet(block []byte) bool {
	if len(block) < 91 {
		return false
	}
	return block[88] == 0x25 && block[89] == 0x2F &&
		(block[90] == 0x40 || block[90] == 0x43 || block[90] == 0x45)
}

func parseVolume(r blockReader, block []byte, joliet bool) (*isoFS, error) {
	if len(block) < 190 {
		return nil, fmt.Errorf("short volume descriptor")
	}
	rec, _, err := parseDirRec(block[156:], joliet)
	if err != nil || rec.lba == 0 || rec.size == 0 {
		return nil, fmt.Errorf("bad root directory")
	}
	rec.isDir = true
	return &isoFS{r: r, joliet: joliet, root: rec}, nil
}

func parseDirRec(b []byte, joliet bool) (dirRec, int, error) {
	if len(b) < 1 || b[0] == 0 {
		return dirRec{}, 0, fmt.Errorf("end")
	}
	recLen := int(b[0])
	if recLen < 34 || recLen > len(b) {
		return dirRec{}, 0, fmt.Errorf("bad record")
	}
	nameLen := int(b[32])
	if 33+nameLen > recLen {
		return dirRec{}, 0, fmt.Errorf("bad name")
	}
	raw := b[33 : 33+nameLen]
	var name string
	if nameLen == 1 && (raw[0] == 0 || raw[0] == 1) {
		if raw[0] == 0 {
			name = "."
		} else {
			name = ".."
		}
	} else if joliet {
		name = decodeJoliet(raw)
	} else {
		name = string(raw)
	}
	rec := dirRec{
		lba:   binary.LittleEndian.Uint32(b[2:6]),
		size:  binary.LittleEndian.Uint32(b[10:14]),
		isDir: b[25]&2 != 0,
		name:  name,
	}
	return rec, recLen, nil
}

func decodeJoliet(b []byte) string {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.BigEndian.Uint16(b[i*2:])
	}
	return string(utf16.Decode(u))
}

func (fs *isoFS) findCobs() (map[string]source, error) {
	found := map[string]source{}
	visited := map[uint32]bool{}
	fs.walk(fs.root, visited, found, 0)
	if err := missingCobs(found); err != nil {
		return nil, err
	}
	return found, nil
}

func (fs *isoFS) walk(dir dirRec, visited map[uint32]bool, found map[string]source, depth int) {
	if !dir.isDir || depth > 12 || visited[dir.lba] {
		return
	}
	visited[dir.lba] = true
	records := fs.readDir(dir)
	for _, rec := range records {
		if rec.name == "." || rec.name == ".." {
			continue
		}
		if rec.isDir {
			if missingCobs(found) == nil {
				return
			}
			fs.walk(rec, visited, found, depth+1)
			continue
		}
		if name, ok := isCobName(rec.name); ok {
			if _, already := found[name]; already {
				continue
			}
			found[name] = extentSource{r: fs.r, lba: rec.lba, size: rec.size, name: name}
		}
	}
}

func (fs *isoFS) readDir(dir dirRec) []dirRec {
	var recs []dirRec
	var consumed uint32
	for consumed < dir.size {
		blockLBA := dir.lba + consumed/cookedSize
		block, err := fs.r.ReadBlock(blockLBA)
		if err != nil {
			break
		}
		off := 0
		for off < len(block) && consumed+uint32(off) < dir.size {
			if block[off] == 0 {
				// Padding to the next sector.
				break
			}
			rec, n, err := parseDirRec(block[off:], fs.joliet)
			if err != nil || n == 0 {
				break
			}
			recs = append(recs, rec)
			off += n
		}
		consumed += cookedSize
	}
	return recs
}
