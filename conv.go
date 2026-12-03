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
	return convertR(path, replace, nil)
}

func key(p string) string { return strings.ToLower(filepath.Clean(p)) }

// taken reports whether p exists on disk or is reserved (a selected input or an
// output already chosen in this batch). Comparison is case-insensitive (Windows).
func taken(p string, reserved map[string]bool) bool {
	return reserved[key(p)] || fileExists(p)
}

// writeNew creates path and fails if it already exists. It never overwrites.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// convertR is convert with a set of reserved paths (lowercased, cleaned) that must
// never be overwritten: the batch's inputs and outputs chosen so far. It adds the
// names it picks to reserved.
func convertR(path string, replace bool, reserved map[string]bool) (out, note string, err error) {
	lastBak = ""
	if reserved == nil {
		reserved = map[string]bool{}
	}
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
		for i := 2; taken(bak, reserved); i++ {
			bak = path + ".bak" + strconv.Itoa(i)
		}
		reserved[key(bak)] = true
		if err = writeNew(bak, b); err != nil {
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
	for i := 2; taken(out, reserved); i++ {
		out = base + ".UTF8 (" + strconv.Itoa(i) + ")" + ext
	}
	reserved[key(out)] = true
	err = writeNew(out, data)
	return
}

func fileExists(p string) bool { _, e := os.Stat(p); return e == nil }

// dedupe removes repeated paths (case-insensitive), keeping order.
func dedupe(ps []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range ps {
		if !seen[key(p)] {
			seen[key(p)] = true
			out = append(out, p)
		}
	}
	return out
}

// convertBatch converts every path. All inputs are reserved up front, so no output
// or backup can overwrite a selected input or another output.
func convertBatch(paths []string, replace bool) (outs []string, errs map[string]error) {
	paths = dedupe(paths)
	reserved := map[string]bool{}
	for _, p := range paths {
		reserved[key(p)] = true
	}
	errs = map[string]error{}
	for _, p := range paths {
		o, _, e := convertR(p, replace, reserved)
		if e != nil {
			errs[p] = e
			continue
		}
		outs = append(outs, o)
	}
	return
}
