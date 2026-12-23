package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

const (
	simple      = "　　船上的人不多，她说：“走吧……”——灯灭了。\r\n　　林晚把日记合上，没有回头。\r\n"
	traditional = "　　船上的人不多，她說：「走吧……」——燈滅了。\r\n　　港口下著雨，晴天的時候她會煮一包麵，十分安靜。\r\n"
)

func must(t *testing.T, text string, c charset) string {
	t.Helper()
	b, err := encode(text, c)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDecode(t *testing.T) {
	for _, c := range []struct {
		text string
		in   charset
	}{
		{simple, utf8Charset}, {"\ufeff" + simple, utf8Charset}, {"", utf8Charset}, {"abc", utf8Charset},
		{simple, gb18030}, {traditional, gb18030}, {simple + "😀𠮷é", gb18030}, {"夜航", gb18030}, {"第一章 灯塔", gb18030},
		{traditional, big5}, {"第一章 燈塔", big5}, {"他說的話", big5},
		{"佢喺度，嘅，咗，" + traditional, big5HK},
		{"\ufeff" + simple + "😀", utf16LE}, {"\ufeff" + traditional, utf16BE},
	} {
		b := must(t, c.text, c.in)
		got, in, err := decode([]byte(b))
		if err != nil || got != c.text || in != c.in && !(c.in == big5HK && in == big5) {
			t.Errorf("%.12q in %s is read as %.12q in %s, %v", c.text, charsetNames[c.in], got, charsetNames[in], err)
		}
	}
	for _, b := range []string{"\xff\xfe\x2d", "\xff\xfe\x00\xd8", "\x89PNG\r\n\x1a\n\x00\x00", "\xd2\xb9\xff", "\xd2"} {
		if got, in, err := decode([]byte(b)); err == nil {
			t.Errorf("%q is read as %q in %s", b, got, charsetNames[in])
		}
	}
}

// Other programs' Big5 opens, whatever character it has, and is not of the
// codes only Hong Kong's has when written.
func TestBig5Codes(t *testing.T) {
	codes := big5Codes()
	if len(codes) < 13000 {
		t.Fatalf("%d characters", len(codes))
	}
	for r, want := range map[rune]string{'包': "\xa5\x5d", '港': "\xb4\xe4", '晴': "\xb4\xb8", '煮': "\xb5\x4e", '十': "\xa4\x51", '中': "\xa4\xa4"} {
		if got := codes[r]; string(got[:]) != want {
			t.Errorf("%c is %x, want %x", r, got, want)
		}
	}
	// All of the characters in daily use, A440 to C67E.
	for lead := 0xa4; lead <= 0xc6; lead++ {
		for trail := 0x40; trail <= 0xfe; trail++ {
			if trail > 0x7e && trail < 0xa1 || lead == 0xc6 && trail > 0x7e {
				continue
			}
			b := []byte{byte(lead), byte(trail)}
			u, err := traditionalchinese.Big5.NewDecoder().Bytes(b)
			if err != nil {
				t.Fatal(err)
			}
			if back, err := encode(string(u), big5); err != nil || !bytes.Equal(back, b) {
				t.Errorf("%x is %s, written as %x, %v", b, u, back, err)
			}
		}
	}
	// And all of GBK's hanzi of GB2312, B0A1 to F7FE.
	for lead := 0xb0; lead <= 0xf7; lead++ {
		for trail := 0xa1; trail <= 0xfe; trail++ {
			b := []byte{byte(lead), byte(trail)}
			if lead == 0xd7 && trail > 0xf9 {
				continue // of no character
			}
			u, _ := simplifiedchinese.GB18030.NewDecoder().Bytes(b)
			if back, err := encode(string(u), gb18030); err != nil || !bytes.Equal(back, b) {
				t.Errorf("%x is %s, written as %x, %v", b, u, back, err)
			}
		}
	}
}

// Saving writes the charset a file is in, and leaves the rest of it alone.
func TestSaveKeepsCharset(t *testing.T) {
	for c, text := range map[charset]string{gb18030: simple, big5: traditional, utf16LE: "\ufeff" + simple} {
		was := must(t, text, c)
		d, path := open(t, was)
		show(d, func(tt *ui.Tester) { tt.Type("夜航") })
		if err := d.Save(); err != nil {
			t.Fatal(err)
		}
		bare, mark := strings.CutPrefix(text, "\ufeff")
		want := "夜航" + bare
		if mark {
			want = "\ufeff" + want
		}
		if got := read(t, path); got != must(t, want, c) {
			t.Errorf("%s: the file has %q", charsetNames[c], got)
		}
		onMain(func() {
			if p := d.Content(); p.converted.Load() || p.told {
				t.Errorf("%s: says it is UTF-8 now", charsetNames[c])
			}
		})
	}
}

// What Big5 cannot write is not lost: the file becomes UTF-8, and the page
// says so, once.
func TestSaveConverts(t *testing.T) {
	d, path := open(t, must(t, traditional, big5))
	show(d, func(tt *ui.Tester) { tt.Type("这") })
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "这"+traditional {
		t.Errorf("the file has %q", got)
	}
	wait(t, "the message", func() (ok bool) { onMain(func() { ok = d.Content().told }); return })
	onMain(func() {
		p := d.Content()
		v := newView(d, p.edit(), d.State(), currentSize())
		tt := ui.NewTester(v.build, 860, 680)
		defer tt.Close()
		v.sayConverted(p, d.State())
		tt.Frame()
		if tt.HasText("已改用 UTF-8 编码保存。") {
			t.Error("the page says so again")
		}
		p.told = false
		v.sayConverted(p, d.State())
		tt.Frame()
		if !tt.HasText("已改用 UTF-8 编码保存。") {
			t.Error("the page does not say so")
		}
		tt.Key(ui.Cmd, ui.KeyZ)
	})
	// It stays UTF-8 even if it could go back.
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != traditional {
		t.Errorf("after undoing the file has %q", got)
	}
}

func TestRecoveryKeepsCharset(t *testing.T) {
	for c := range charsetNames {
		p := &page{text: "这是夜航\n第二行", charset: charset(c)}
		var b bytes.Buffer
		if err := writeRecovery(&b, p.snapshot()); err != nil {
			t.Fatal(err)
		}
		if got, err := readRecovery(&b); err != nil || got.text != p.text || got.charset != p.charset {
			t.Errorf("%s comes back as %+v, %v", charsetNames[c], got, err)
		}
	}
	// Copies of before.
	if got, err := readRecovery(strings.NewReader(simple)); err != nil || got.text != simple || got.charset != utf8Charset {
		t.Errorf("a plain copy comes back as %+v, %v", got, err)
	}
}

func BenchmarkDecodeGBK(b *testing.B) {
	s, _ := encode(strings.Repeat(simple, 1<<15), gb18030)
	b.SetBytes(int64(len(s)))
	for b.Loop() {
		if _, c, err := decode(s); err != nil || c != gb18030 {
			b.Fatal(c, err)
		}
	}
}
