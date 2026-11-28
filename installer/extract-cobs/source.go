package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// The three archive files the remake needs, with the canonical names we write.
var cobNames = []string{"ASCEND00.COB", "ASCEND01.COB", "ASCEND02.COB"}

func isCobName(name string) (string, bool) {
	n := canonName(name)
	for _, want := range cobNames {
		if n == want {
			return want, true
		}
	}
	return "", false
}

func canonName(name string) string {
	name = strings.TrimSpace(name)
	// ISO 9660 version suffix, e.g. ASCEND00.COB;1
	if i := strings.LastIndex(name, ";"); i >= 0 {
		ver := name[i+1:]
		if ver != "" && isAllDigits(ver) {
			name = name[:i]
		}
	}
	return strings.ToUpper(name)
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// source is one COB that can be copied from a folder or from a disc image.
type source interface {
	copyTo(dst string) error
}

type fileSource struct {
	path string
}

func (s fileSource) copyTo(dst string) error {
	in, err := os.Open(s.path)
	if err != nil {
		return fmt.Errorf("we could not read %s (%v)", filepath.Base(s.path), err)
	}
	defer in.Close()
	return writeFile(dst, in)
}

type extentSource struct {
	r    blockReader
	lba  uint32
	size uint32
	name string
}

func (s extentSource) copyTo(dst string) error {
	return writeFile(dst, &extentReader{r: s.r, lba: s.lba, size: int64(s.size)})
}

func writeFile(dst string, r io.Reader) error {
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("we could not write the game files (%v)", err)
	}
	_, copyErr := io.Copy(out, r)
	closeErr := out.Close()
	if copyErr != nil {
		os.Remove(tmp)
		return fmt.Errorf("we could not copy the game files (%v)", copyErr)
	}
	if closeErr != nil {
		os.Remove(tmp)
		return fmt.Errorf("we could not write the game files (%v)", closeErr)
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("we could not write the game files (%v)", err)
	}
	return nil
}

func missingCobs(found map[string]source) error {
	var miss []string
	for _, n := range cobNames {
		if _, ok := found[n]; !ok {
			miss = append(miss, n)
		}
	}
	if len(miss) == 0 {
		return nil
	}
	return fmt.Errorf("that folder or disc image does not look like Ascendancy. We need the files ASCEND00.COB, ASCEND01.COB and ASCEND02.COB, but we could not find %s", strings.Join(miss, ", "))
}
