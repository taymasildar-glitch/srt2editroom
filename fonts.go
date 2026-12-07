package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf16"
)

var fontDirs = []string{
	"/System/Library/Fonts",
	"/System/Library/Fonts/Supplemental",
	"/Library/Fonts",
	homeDir() + "/Library/Fonts",
}

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

// installedFonts lists the family names of the fonts on this Mac.
func installedFonts() []string {
	seen := map[string]bool{}
	for _, dir := range fontDirs {
		filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".ttf", ".otf", ".ttc", ".otc":
			default:
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			for _, fam := range fontFamilies(data) {
				if fam != "" && !strings.HasPrefix(fam, ".") {
					seen[fam] = true
				}
			}
			return nil
		})
	}
	fonts := make([]string, 0, len(seen))
	for f := range seen {
		fonts = append(fonts, f)
	}
	sort.Strings(fonts)
	return fonts
}

// fontFamilies reads the family names from a TTF/OTF/TTC sfnt.
func fontFamilies(data []byte) []string {
	if len(data) < 12 {
		return nil
	}
	if string(data[:4]) == "ttcf" {
		n := int(be32(data[8:]))
		if n < 0 || 12+4*n > len(data) {
			return nil
		}
		var out []string
		for i := 0; i < n; i++ {
			if fam := familyAt(data, int(be32(data[12+4*i:]))); fam != "" {
				out = append(out, fam)
			}
		}
		return out
	}
	if fam := familyAt(data, 0); fam != "" {
		return []string{fam}
	}
	return nil
}

func familyAt(data []byte, base int) string {
	if base < 0 || base+12 > len(data) {
		return ""
	}
	numTables := int(be16(data[base+4:]))
	nameOff, nameLen := -1, 0
	for i := 0; i < numTables; i++ {
		rec := base + 12 + 16*i
		if rec+16 > len(data) {
			return ""
		}
		if string(data[rec:rec+4]) == "name" {
			nameOff = int(be32(data[rec+8:]))
			nameLen = int(be32(data[rec+12:]))
		}
	}
	if nameOff < 0 || nameOff+nameLen > len(data) || nameOff+6 > len(data) {
		return ""
	}
	table := data[nameOff : nameOff+nameLen]
	count := int(be16(table[2:]))
	strOff := int(be16(table[4:]))
	if 6+12*count > len(table) {
		return ""
	}

	best := ""
	for i := 0; i < count; i++ {
		r := table[6+12*i:]
		platform := be16(r)
		nameID := be16(r[6:])
		length := int(be16(r[8:]))
		offset := int(be16(r[10:]))
		if platform != 0 && platform != 1 && platform != 3 {
			continue
		}
		if nameID != 1 && nameID != 16 {
			continue
		}
		start := strOff + offset
		if start < 0 || start+length > len(table) {
			continue
		}
		var name string
		if platform == 1 {
			name = decodeMacRoman(table[start : start+length])
		} else {
			name = decodeUTF16(table[start : start+length])
		}
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		// Typographic family (16) wins over legacy family (1).
		if nameID == 16 {
			return name
		}
		if best == "" {
			best = name
		}
	}
	return best
}

// shortcut: MacRoman names are read as Latin-1, so accents in old fonts may be off; fine for picking a family.
func decodeMacRoman(b []byte) string {
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

func decodeUTF16(b []byte) string {
	if len(b)%2 != 0 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u = append(u, binary.BigEndian.Uint16(b[i:]))
	}
	return string(utf16.Decode(u))
}

func be16(b []byte) uint16 { return binary.BigEndian.Uint16(b[:2]) }
func be32(b []byte) uint32 { return binary.BigEndian.Uint32(b[:4]) }
