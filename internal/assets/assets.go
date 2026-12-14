// Package assets loads the Satan's Hollow ROM set (MAME "shollow" layout)
// from a zip file or a folder. Nothing of Bally Midway's is bundled with the
// program.
package assets

import (
	"archive/zip"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ROMs holds every region the board needs.
type ROMs struct {
	Main  []byte // 0xc000 program, $0000-$bfff
	Sound []byte // 0x3000 SSIO program, $0000-$2fff
	GFX1  []byte // 0x4000 background tiles
	GFX2  []byte // 0x8000 sprites
	PROM  []byte // 0x20 the SSIO's volume PROM
}

type part struct {
	name   string
	region *[]byte
	offset int
	size   int
	crc    uint32
	alt    []string
}

// MissingError lists the ROM files that could not be found.
type MissingError struct{ Missing []string }

func (e *MissingError) Error() string {
	return "missing ROM files: " + strings.Join(e.Missing, ", ")
}

func (r *ROMs) parts() []part {
	return []part{
		{"sh-pro.00", &r.Main, 0x0000, 0x2000, 0x95e2b800, nil},
		{"sh-pro.01", &r.Main, 0x2000, 0x2000, 0xb99f6ff8, nil},
		{"sh-pro.02", &r.Main, 0x4000, 0x2000, 0x1202c7b2, nil},
		{"sh-pro.03", &r.Main, 0x6000, 0x2000, 0x0a64afb9, nil},
		{"sh-pro.04", &r.Main, 0x8000, 0x2000, 0x22fa9175, nil},
		{"sh-pro.05", &r.Main, 0xa000, 0x2000, 0x1716e2bb, nil},
		{"sh-snd.01", &r.Sound, 0x0000, 0x1000, 0x55a297cc, nil},
		{"sh-snd.02", &r.Sound, 0x1000, 0x1000, 0x46fc31f6, nil},
		{"sh-snd.03", &r.Sound, 0x2000, 0x1000, 0xb1f4a6a8, nil},
		{"sh-bg.00", &r.GFX1, 0x0000, 0x2000, 0x3e2b333c, nil},
		{"sh-bg.01", &r.GFX1, 0x2000, 0x2000, 0xd1d70cc4, nil},
		{"sh-fg.00", &r.GFX2, 0x0000, 0x2000, 0x33f4554e, nil},
		{"sh-fg.01", &r.GFX2, 0x2000, 0x2000, 0xba1a38b4, nil},
		{"sh-fg.02", &r.GFX2, 0x4000, 0x2000, 0x6b57f6da, nil},
		{"sh-fg.03", &r.GFX2, 0x6000, 0x2000, 0x37ea9d07, nil},
		{"82s123.12d", &r.PROM, 0x0000, 0x0020, 0xe1281ee9, nil},
	}
}

// Load reads the ROM set from one or more zip files or folders. Files are
// matched by CRC first (so renamed dumps work) and by name second.
func Load(paths ...string) (*ROMs, error) {
	files := map[string][]byte{}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if st.IsDir() {
			ents, _ := os.ReadDir(p)
			for _, e := range ents {
				if e.IsDir() {
					continue
				}
				if d, err := os.ReadFile(filepath.Join(p, e.Name())); err == nil && len(d) <= 0x10000 {
					files[strings.ToLower(e.Name())] = d
				}
			}
			continue
		}
		zr, err := zip.OpenReader(p)
		if err != nil {
			continue
		}
		for _, f := range zr.File {
			if f.UncompressedSize64 > 0x10000 {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			d, err := io.ReadAll(rc)
			rc.Close()
			if err == nil {
				files[strings.ToLower(filepath.Base(f.Name))] = d
			}
		}
		zr.Close()
	}
	byCRC := map[uint32][]byte{}
	for _, d := range files {
		byCRC[crc32.ChecksumIEEE(d)] = d
	}
	r := &ROMs{
		Main: make([]byte, 0xc000), Sound: make([]byte, 0x3000),
		GFX1: make([]byte, 0x4000), GFX2: make([]byte, 0x8000), PROM: make([]byte, 0x20),
	}
	var missing []string
	for _, p := range r.parts() {
		d, ok := byCRC[p.crc]
		if !ok {
			for _, n := range append([]string{p.name}, p.alt...) {
				if x, ok2 := files[n]; ok2 && len(x) == p.size {
					d, ok = x, true
					break
				}
			}
		}
		if !ok || len(d) != p.size {
			missing = append(missing, p.name)
			continue
		}
		copy((*p.region)[p.offset:], d)
	}
	if len(missing) > 0 {
		return nil, &MissingError{missing}
	}
	return r, nil
}
