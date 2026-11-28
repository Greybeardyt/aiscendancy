package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
)

type cueTrack struct {
	binPath    string
	sectorSize int
	dataOff    int
	index01    int64 // start sector of the track inside the bin
	isData     bool
}

func parseCueFile(path string) (*cueTrack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("we could not read that .cue file (%v)", err)
	}
	text := decodeCue(data)
	dir := filepath.Dir(path)

	var file string
	var fileType string
	var tracks []cueTrack
	var cur *cueTrack

	flush := func() {
		if cur != nil {
			tracks = append(tracks, *cur)
			cur = nil
		}
	}

	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "REM ") {
			continue
		}
		kw, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		kw = strings.ToUpper(kw)
		rest = strings.TrimSpace(rest)
		switch kw {
		case "FILE":
			flush()
			name, typ := splitCueFile(rest)
			file = name
			fileType = strings.ToUpper(typ)
		case "TRACK":
			flush()
			fields := strings.Fields(rest)
			if len(fields) < 2 || file == "" {
				continue
			}
			mode := strings.ToUpper(fields[len(fields)-1])
			t := cueTrack{binPath: resolveCueBin(dir, file)}
			t.sectorSize, t.dataOff, t.isData = cueMode(mode, fileType)
			cur = &t
		case "INDEX":
			if cur == nil {
				continue
			}
			fields := strings.Fields(rest)
			if len(fields) < 2 {
				continue
			}
			if fields[0] == "01" || fields[0] == "1" {
				sec, err := parseMSF(fields[1])
				if err == nil {
					cur.index01 = sec
				}
			}
		}
	}
	flush()

	for i := range tracks {
		t := &tracks[i]
		if t.isData && t.binPath != "" {
			if _, err := os.Stat(t.binPath); err != nil {
				return nil, fmt.Errorf("the disc image named in the .cue file is missing (%s)", filepath.Base(t.binPath))
			}
			return t, nil
		}
	}
	return nil, fmt.Errorf("that .cue file does not describe a data disc we can read")
}

func decodeCue(data []byte) string {
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		u := make([]uint16, (len(data)-2)/2)
		for i := range u {
			u[i] = uint16(data[2+i*2]) | uint16(data[3+i*2])<<8
		}
		return string(utf16.Decode(u))
	}
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		u := make([]uint16, (len(data)-2)/2)
		for i := range u {
			u[i] = uint16(data[3+i*2]) | uint16(data[2+i*2])<<8
		}
		return string(utf16.Decode(u))
	}
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		data = data[3:]
	}
	return string(data)
}

func splitCueFile(rest string) (name, typ string) {
	rest = strings.TrimSpace(rest)
	if strings.HasPrefix(rest, "\"") {
		end := strings.LastIndex(rest[1:], "\"")
		if end >= 0 {
			name = rest[1 : 1+end]
			typ = strings.TrimSpace(rest[2+end:])
			return name, typ
		}
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return "", ""
	}
	typ = fields[len(fields)-1]
	name = strings.Trim(strings.Join(fields[:len(fields)-1], " "), "\"")
	return name, typ
}

func resolveCueBin(dir, name string) string {
	name = strings.ReplaceAll(name, "\\", string(os.PathSeparator))
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(dir, name)
}

func cueMode(mode, fileType string) (size, off int, data bool) {
	if strings.HasPrefix(fileType, "WAVE") || strings.HasPrefix(fileType, "MP3") {
		return 0, 0, false
	}
	switch mode {
	case "MODE1/2048":
		return 2048, 0, true
	case "MODE1/2352":
		return 2352, 16, true
	case "MODE2/2352":
		return 2352, 24, true
	case "MODE2/2336":
		return 2336, 8, true
	case "MODE2/2048":
		return 2048, 0, true
	default:
		if strings.HasPrefix(mode, "MODE1") || strings.HasPrefix(mode, "MODE2") {
			// Unknown size; let the image probe decide.
			return 0, 0, true
		}
		return 0, 0, false
	}
}

func parseMSF(s string) (int64, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("bad MSF")
	}
	m, err1 := strconv.Atoi(parts[0])
	sec, err2 := strconv.Atoi(parts[1])
	f, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, fmt.Errorf("bad MSF")
	}
	return int64(m*60*75 + sec*75 + f), nil
}
