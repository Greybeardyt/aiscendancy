package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const cookedSize = 2048

// Common raw CD sector layouts: size of each sector, and where the 2048
// bytes of user data sit inside it.
var sectorLayouts = []struct {
	size, dataOff int
}{
	{2048, 0},  // cooked ISO / MODE1/2048
	{2352, 16}, // MODE1/2352
	{2352, 24}, // MODE2/2352 Form 1
	{2448, 16}, // 2352 + 96-byte subchannel
	{2448, 24},
	{2336, 8}, // MODE2/2336
	{2368, 16},
}

type blockReader interface {
	ReadBlock(lba uint32) ([]byte, error)
	Close() error
}

type imageReader struct {
	f       *os.File
	secSize int
	dataOff int
	// start is the first sector of the ISO filesystem inside the image
	// (INDEX 01 of a data track, usually 0).
	start int64
}

func (r *imageReader) Close() error { return r.f.Close() }

func (r *imageReader) ReadBlock(lba uint32) ([]byte, error) {
	off := (r.start+int64(lba))*int64(r.secSize) + int64(r.dataOff)
	buf := make([]byte, cookedSize)
	n, err := r.f.ReadAt(buf, off)
	if n == cookedSize {
		return buf, nil
	}
	if n == 0 && err != nil {
		return nil, err
	}
	if n < cookedSize {
		return nil, io.ErrUnexpectedEOF
	}
	return buf, err
}

type extentReader struct {
	r    blockReader
	lba  uint32
	size int64
	pos  int64
	buf  []byte
}

func (e *extentReader) Read(p []byte) (int, error) {
	if e.pos >= e.size {
		return 0, io.EOF
	}
	var n int
	for n < len(p) && e.pos < e.size {
		if e.buf == nil || int(e.pos%cookedSize) == 0 {
			block := uint32(e.pos / cookedSize)
			b, err := e.r.ReadBlock(e.lba + block)
			if err != nil {
				if n == 0 {
					return 0, err
				}
				return n, err
			}
			e.buf = b
		}
		start := int(e.pos % cookedSize)
		remain := e.size - e.pos
		chunk := e.buf[start:]
		if int64(len(chunk)) > remain {
			chunk = chunk[:remain]
		}
		c := copy(p[n:], chunk)
		n += c
		e.pos += int64(c)
	}
	if e.pos >= e.size {
		return n, io.EOF
	}
	return n, nil
}

func looksLikePVD(block []byte) bool {
	if len(block) < 7 {
		return false
	}
	if string(block[1:6]) != "CD001" {
		return false
	}
	// Type 1 = primary, 2 = supplementary (Joliet), 255 = terminator.
	return block[0] == 1 || block[0] == 2
}

func openImageFile(path string, startSector int64, forcedSize, forcedOff int) (*imageReader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("we could not open that disc image (%v)", err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("we could not read that disc image (%v)", err)
	}
	if forcedSize > 0 {
		r := &imageReader{f: f, secSize: forcedSize, dataOff: forcedOff, start: startSector}
		if err := r.verify(); err != nil {
			f.Close()
			return nil, err
		}
		return r, nil
	}
	// Prefer layouts that match the file length and have a volume descriptor
	// at logical sector 16.
	var tried string
	for _, lay := range sectorLayouts {
		if info.Size() < int64(lay.size)*17 {
			continue
		}
		// If the length is not a multiple, still try — some images have a tail.
		r := &imageReader{f: f, secSize: lay.size, dataOff: lay.dataOff, start: startSector}
		if r.verify() == nil {
			return r, nil
		}
		tried = layName(lay.size, lay.dataOff)
	}
	// Last resort: search the first few megabytes for "CD001".
	if r, err := scanForISO(f, info.Size(), startSector); err == nil {
		return r, nil
	}
	f.Close()
	if tried == "" {
		return nil, fmt.Errorf("that file does not look like a CD or ISO we can read")
	}
	return nil, fmt.Errorf("that disc image does not look like a CD or ISO we can read")
}

func (r *imageReader) verify() error {
	block, err := r.ReadBlock(16)
	if err != nil {
		return err
	}
	if !looksLikePVD(block) {
		return fmt.Errorf("no ISO volume descriptor")
	}
	// Logical block size at offset 128, little-endian 16-bit.
	if len(block) >= 130 {
		lbs := binary.LittleEndian.Uint16(block[128:130])
		if lbs != 0 && lbs != cookedSize {
			return fmt.Errorf("unsupported block size")
		}
	}
	return nil
}

func scanForISO(f *os.File, size, startSector int64) (*imageReader, error) {
	const window = 8 << 20 // 8 MiB
	n := window
	if int64(n) > size {
		n = int(size)
	}
	buf := make([]byte, n)
	got, err := f.ReadAt(buf, 0)
	if got < 6 {
		return nil, err
	}
	needle := []byte("CD001")
	for _, lay := range sectorLayouts {
		// Volume descriptor is at logical sector 16 of the track.
		// Search so that CD001 sits at offset 1 of a user-data block.
		step := lay.size
		if step <= 0 {
			continue
		}
		for off := 0; off+6 <= got; off++ {
			if buf[off] != 'C' {
				continue
			}
			if string(buf[off:off+5]) != string(needle) {
				continue
			}
			// CD001 at byte 1 of the cooked sector: data starts at off-1.
			dataAt := off - 1
			if dataAt < 0 {
				continue
			}
			if buf[dataAt] != 1 && buf[dataAt] != 2 {
				continue
			}
			if dataAt < lay.dataOff {
				continue
			}
			sectorStart := dataAt - lay.dataOff
			if sectorStart%step != 0 {
				continue
			}
			// This should be logical sector 16, so the ISO start in sector units:
			sec := int64(sectorStart / step)
			if sec < 16 {
				continue
			}
			r := &imageReader{f: f, secSize: lay.size, dataOff: lay.dataOff, start: sec - 16}
			if r.verify() == nil {
				_ = startSector // startSector already applied if we came from a cue; scan is a fallback for raw files
				return r, nil
			}
		}
	}
	return nil, fmt.Errorf("not an ISO")
}

func layName(size, off int) string { return fmt.Sprintf("%d/%d", size, off) }
