package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
)

const ar = "مرحبا بالعالم، ازيك يا صاحبي"

var samples = map[string]string{
	"srt": "1\n00:00:01,000 --> 00:00:03,000\n" + ar + "\n",
	"ass": "[Script Info]\nScriptType: v4.00+\n\n[Events]\nDialogue: 0,0:00:01.00,0:00:03.00,Default,,0,0,0,," + ar + "\n",
	"ssa": "[Script Info]\nScriptType: v4.00\n\n[Events]\nDialogue: Marked=0,0:00:01.00,0:00:03.00,Default,,0,0,0,," + ar + "\n",
	"vtt": "WEBVTT\n\n00:00:01.000 --> 00:00:03.000\n" + ar + "\n",
	"sub": "{25}{75}" + ar + "\n",
	"txt": "[00:01] " + ar + "\n",
	"smi": "<SAMI><BODY><SYNC Start=1000><P Class=AR>" + ar + "</BODY></SAMI>\n",
	"lrc": "[00:01.00]" + ar + "\n",
}

func TestFormats(t *testing.T) {
	d := t.TempDir()
	for ext, s := range samples {
		enc, _ := charmap.Windows1256.NewEncoder().String(s)
		p := filepath.Join(d, "a."+ext)
		os.WriteFile(p, []byte(enc), 0644)
		out, _, err := convert(p, false)
		got, _ := os.ReadFile(out)
		if err != nil || !bytes.Equal(got, append(append([]byte{}, bom...), s...)) {
			t.Fatal(ext, err)
		}
		t.Log("OK cp1256 ->", filepath.Base(out))
	}
	// UTF-16 LE with BOM
	u := utf16.Encode([]rune(samples["srt"]))
	b := []byte{0xFF, 0xFE}
	for _, c := range u {
		b = append(b, byte(c), byte(c>>8))
	}
	os.WriteFile(d+"/u16.srt", b, 0644)
	out, n, err := convert(d+"/u16.srt", false)
	got, _ := os.ReadFile(out)
	if err != nil || !bytes.Equal(got, append(append([]byte{}, bom...), samples["srt"]...)) {
		t.Fatal("utf16", err)
	}
	t.Log("OK utf16:", n)
	// UTF-8 with BOM already
	os.WriteFile(d+"/b.srt", append(append([]byte{}, bom...), samples["srt"]...), 0644)
	out, n, err = convert(d+"/b.srt", false)
	got, _ = os.ReadFile(out)
	if err != nil || bytes.Count(got, bom) != 1 {
		t.Fatal("bom dup")
	}
	t.Log("OK bom:", n)
	// binary VobSub-like rejected
	os.WriteFile(d+"/v.sub", []byte{0, 0, 1, 0xBA, 0x44, 0, 0, 0}, 0644)
	if _, _, err = convert(d+"/v.sub", false); err == nil {
		t.Fatal("binary accepted")
	}
	t.Log("OK binary rejected:", err)
	// empty
	os.WriteFile(d+"/e.srt", nil, 0644)
	if _, _, err = convert(d+"/e.srt", false); err == nil {
		t.Fatal("empty accepted")
	}
}

func TestReplace(t *testing.T) {
	d := t.TempDir()
	s := samples["srt"]
	enc, _ := charmap.Windows1256.NewEncoder().String(s)
	p := d + "/m.srt"
	os.WriteFile(p, []byte(enc), 0644)
	out, n, err := convert(p, true)
	got, _ := os.ReadFile(p)
	bak, _ := os.ReadFile(p + ".bak")
	if err != nil || out != p || !bytes.Equal(got, append(append([]byte{}, bom...), s...)) || !bytes.Equal(bak, []byte(enc)) {
		t.Fatal(err)
	}
	t.Log("OK replace:", n)
	// second replace must not clobber first backup
	os.WriteFile(p, []byte(enc), 0644)
	convert(p, true)
	if _, e := os.Stat(p + ".bak2"); e != nil {
		t.Fatal("bak2 missing")
	}
	t.Log("OK bak2")
}
