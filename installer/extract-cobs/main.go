// Command extract-cobs copies the original Ascendancy game files
// (ASCEND00.COB, ASCEND01.COB, ASCEND02.COB) from an installed folder,
// a CD / mounted disc image, or a disc image file (.iso, .bin, .cue,
// .img, .mdf) into a destination folder.
//
// It does not contain any original game data itself.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const usageText = `extract-cobs finds the original Ascendancy game files and copies them.

Usage:
  extract-cobs --src PATH --dst DIR
  extract-cobs --src PATH --check

PATH may be a folder, a CD or mounted disc (a drive letter), or a disc
image file (.iso, .bin, .cue, .img or .mdf).

--check only verifies that the three files can be found; it writes nothing.
`

func main() {
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usageText)
	}
	src := flag.String("src", "", "folder, drive, or disc image")
	dst := flag.String("dst", "", "folder to copy the game files into")
	check := flag.Bool("check", false, "only verify the game files are present")
	flag.Parse()

	if strings.TrimSpace(*src) == "" {
		fmt.Fprintln(os.Stderr, "Please say where to look with --src (a folder, a drive, or a disc image file).")
		os.Exit(2)
	}
	if !*check && strings.TrimSpace(*dst) == "" {
		fmt.Fprintln(os.Stderr, "Please say where to copy the files with --dst.")
		os.Exit(2)
	}

	found, err := locateCobs(*src)
	if err != nil {
		fmt.Fprintln(os.Stderr, friendly(err))
		os.Exit(1)
	}
	if *check {
		fmt.Println("Found the original Ascendancy game files.")
		os.Exit(0)
	}
	if err := copyCobs(found, *dst); err != nil {
		fmt.Fprintln(os.Stderr, friendly(err))
		os.Exit(1)
	}
	fmt.Printf("Copied the original Ascendancy game files to %s.\n", *dst)
}

func friendly(err error) string {
	if err == nil {
		return "Something went wrong."
	}
	msg := err.Error()
	// Already phrased for a non-technical reader.
	if len(msg) > 0 {
		// Capitalise the first letter for the installer log.
		return strings.ToUpper(msg[:1]) + msg[1:]
	}
	return "We could not read the original game files from that folder or disc image."
}

func locateCobs(src string) (map[string]source, error) {
	src = strings.TrimSpace(src)
	// Allow a Windows drive like D: or D:\
	if len(src) == 2 && src[1] == ':' {
		src += string(os.PathSeparator)
	}
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("we cannot find that folder or file. Please check the path and try again")
		}
		return nil, fmt.Errorf("we could not open that folder or file (%v)", err)
	}
	if info.IsDir() {
		return findCobsInDir(src)
	}
	return findCobsInImage(src)
}

func copyCobs(found map[string]source, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return fmt.Errorf("we could not create the folder for the game files (%v)", err)
	}
	for _, name := range cobNames {
		src := found[name]
		out := filepath.Join(dst, name)
		if err := src.copyTo(out); err != nil {
			// Do not leave a half-written set behind.
			for _, n := range cobNames {
				os.Remove(filepath.Join(dst, n))
			}
			return err
		}
	}
	return nil
}
