package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Directories the original installer and CD layouts often used.
var commonSubdirs = []string{"ASCEND", "Ascend", "GAME", "game", "DATA", "data", "Ascendancy"}

const maxWalkDepth = 5

func findCobsInDir(root string) (map[string]source, error) {
	found := map[string]source{}
	// The folder itself, then a few well-known subfolders, then a shallow walk.
	if err := collectCobs(root, found); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("we could not read that folder (%v)", err)
	}
	if missingCobs(found) == nil {
		return found, nil
	}
	for _, sub := range commonSubdirs {
		dir := filepath.Join(root, sub)
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		_ = collectCobs(dir, found)
		if missingCobs(found) == nil {
			return found, nil
		}
	}
	walkCobs(root, 0, found)
	if err := missingCobs(found); err != nil {
		return nil, err
	}
	return found, nil
}

func collectCobs(dir string, found map[string]source) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		if name, ok := isCobName(e.Name()); ok {
			if _, already := found[name]; already {
				continue
			}
			found[name] = fileSource{path: filepath.Join(dir, e.Name())}
		}
	}
	return nil
}

func walkCobs(dir string, depth int, found map[string]source) {
	if depth >= maxWalkDepth || missingCobs(found) == nil {
		return
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	if depth > 0 {
		_ = collectCobs(dir, found)
		if missingCobs(found) == nil {
			return
		}
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if name == "." || name == ".." {
			continue
		}
		// Skip obvious non-game folders if someone pointed at a home or drive root.
		low := strings.ToLower(name)
		switch low {
		case "windows", "program files", "program files (x86)", "system volume information",
			"$recycle.bin", "recycler", "users", "documents and settings":
			continue
		}
		walkCobs(filepath.Join(dir, name), depth+1, found)
		if missingCobs(found) == nil {
			return
		}
	}
}
