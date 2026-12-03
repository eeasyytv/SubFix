package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

var errEmpty = errors.New("empty")
var errBinary = errors.New("binary")
var lastBak string

var bom = []byte{0xEF, 0xBB, 0xBF}

// convert reads path, writes name.UTF8.ext next to it (UTF-8 with BOM).
func convert(path string, replace bool) (out, note string, err error) {
	lastBak = ""
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if len(b) == 0 {
		err = errEmpty
		return
	}
	isU16 := len(b) >= 2 && ((b[0] == 0xFF && b[1] == 0xFE) || (b[0] == 0xFE && b[1] == 0xFF))
	if !isU16 && bytes.IndexByte(b, 0) >= 0 {
		err = errBinary
		return
	}
	var text string
	switch {
	case bytes.HasPrefix(b, bom):
		text = string(b[3:])
		note = "utf8bom"
	case len(b) >= 2 && ((b[0] == 0xFF && b[1] == 0xFE) || (b[0] == 0xFE && b[1] == 0xFF)):
		u := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			if b[0] == 0xFF {
				u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
			} else {
				u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
			}
		}
		text = string(utf16.Decode(u))
		note = "utf16"
	case utf8.Valid(b):
		text = string(b)
		note = "utf8"
	default:
		d, e := charmap.Windows1256.NewDecoder().Bytes(b)
		if e != nil {
			err = e
			return
		}
		text = string(d)
		note = "cp1256"
	}
	data := append(append([]byte{}, bom...), []byte(text)...)
	if replace {
		bak := path + ".bak"
		for i := 2; fileExists(bak); i++ {
			bak = path + ".bak" + strconv.Itoa(i)
		}
		if err = os.WriteFile(bak, b, 0644); err != nil {
			return
		}
		out = path
		lastBak = filepath.Base(bak)
		err = os.WriteFile(out, data, 0644)
		return
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	out = base + ".UTF8" + ext
	err = os.WriteFile(out, data, 0644)
	return
}

func fileExists(p string) bool { _, e := os.Stat(p); return e == nil }
