package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
)

// charset is the encoding of a file. A file is written in the one it was
// read in, and read only in one that gives back every byte of it, so that
// saving changes what was typed and nothing else.
type charset uint8

const (
	utf8Charset charset = iota
	gb18030             // and GBK and GB2312, which it has all of
	big5
	big5HK // with the characters of Hong Kong
	utf16LE
	utf16BE
)

// charsetNames are what recovery copies call them.
var charsetNames = [...]string{"utf-8", "gb18030", "big5", "big5-hkscs", "utf-16le", "utf-16be"}

var (
	errCharset = errors.New("无法识别文本编码。")
	// errCannotEncode is of text with characters its charset has not.
	errCannotEncode = errors.New("text has characters its encoding cannot write")
)

// decode returns the text of a file, and the charset it is in.
func decode(b []byte) (string, charset, error) {
	switch {
	case bytes.HasPrefix(b, []byte("\xff\xfe")):
		return decodeAs(b, utf16LE)
	case bytes.HasPrefix(b, []byte("\xfe\xff")):
		return decodeAs(b, utf16BE)
	case utf8.Valid(b):
		return string(b), utf8Charset, nil
	case bytes.IndexByte(b, 0) >= 0:
		return "", 0, errCharset // no text
	}
	text, c, err := decodeAs(b, gb18030)
	for _, o := range []charset{big5, big5HK} {
		if t, _, e := decodeAs(b, o); e == nil {
			if err != nil || common(t) > common(text) {
				text, c, err = t, o, nil
			}
			break
		}
	}
	return text, c, err
}

// decodeAs reads b as c, if that gives all of it back.
func decodeAs(b []byte, c charset) (string, charset, error) {
	u, err := c.encoding().NewDecoder().Bytes(b)
	if err != nil || bytes.Contains(u, []byte("\ufffd")) {
		return "", 0, errCharset
	}
	text := string(u)
	if back, err := encode(text, c); err != nil || !bytes.Equal(back, b) {
		return "", 0, errCharset
	}
	return text, c, nil
}

func (c charset) encoding() encoding.Encoding {
	switch c {
	case gb18030:
		return simplifiedchinese.GB18030
	case big5, big5HK:
		return traditionalchinese.Big5
	case utf16LE: // whose byte order mark stays in the text, as UTF-8's does
		return unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
	case utf16BE:
		return unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM)
	}
	return encoding.Nop
}

// encode returns text in c.
func encode(text string, c charset) ([]byte, error) {
	if c == utf8Charset {
		return []byte(text), nil
	}
	if c != big5 && c != big5HK {
		b, err := c.encoding().NewEncoder().Bytes([]byte(text))
		if err != nil {
			return nil, errCannotEncode
		}
		return b, nil
	}
	codes := big5Codes()
	more := c.encoding().NewEncoder()
	b := make([]byte, 0, len(text))
	for _, r := range text {
		if r < utf8.RuneSelf {
			b = append(b, byte(r))
		} else if code, ok := codes[r]; ok {
			b = append(b, code[0], code[1])
		} else if s, err := more.String(string(r)); c == big5HK && err == nil {
			b = append(b, s...)
		} else {
			return nil, errCannotEncode
		}
	}
	return b, nil
}

// big5Codes are the codes of Big5 without those of Hong Kong, which other
// programs may not read. Of a character's codes the first is the one in
// use, but for the few whose last is, as the WHATWG's Encoding Standard
// has it.
var big5Codes = sync.OnceValue(func() map[rune][2]byte {
	codes := map[rune][2]byte{}
	d := traditionalchinese.Big5.NewDecoder()
	for lead := 0xa1; lead <= 0xf9; lead++ {
		for trail := 0x40; trail <= 0xfe; trail++ {
			if trail > 0x7e && trail < 0xa1 {
				continue
			}
			code := [2]byte{byte(lead), byte(trail)}
			s, err := d.String(string(code[:]))
			r, n := utf8.DecodeRuneInString(s)
			if err != nil || r == utf8.RuneError || n != len(s) {
				continue
			}
			if _, ok := codes[r]; !ok || strings.ContainsRune("═╞╡╪十卅", r) {
				codes[r] = code
			}
		}
	}
	return codes
})

// often are characters and punctuation that much of any Chinese text is of,
// simplified and traditional.
const often = "，。、：；？！“”‘’「」『』…—《》（）　" +
	"的一是了我不人在他有这个上们来到时大地为子中你说生国年着就那和要她出也得里后自以会" +
	"可下而过天去能对小多然于心学么之都好看起发当没成只如事把还用第样道想作种开手十又前" +
	"家头见两从面回但与己让问很什吃它些老走身无已经间点望声真门叫话给张外二三四五六日月" +
	"這個們來時為說國著裡後會過對學麼還樣種開見兩從與讓問無經間點聲門話給張"

// common returns how much of text, of what is not ASCII, are characters used
// often: near nothing for a text read in another charset than its own.
func common(text string) float64 {
	n, all := 0, 0
	for _, r := range text {
		if r < utf8.RuneSelf {
			continue
		}
		if all++; strings.ContainsRune(often, r) {
			n++
		}
		if all == 20000 {
			break
		}
	}
	return float64(n) / float64(max(all, 1))
}

// recoveryMark starts a recovery copy that says the charset of its file,
// after it and up to a new line. The text follows in UTF-8.
const recoveryMark = "\x00crane "

func readRecovery(r io.Reader) (*page, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if rest, ok := strings.CutPrefix(string(b), recoveryMark); ok {
		name, text, _ := strings.Cut(rest, "\n")
		for c, n := range charsetNames {
			if n == name {
				return &page{text: text, charset: charset(c)}, nil
			}
		}
	}
	return readPage(bytes.NewReader(b))
}

func writeRecovery(w io.Writer, p *page) error {
	s := p.source()
	if p.charset != utf8Charset {
		s = recoveryMark + charsetNames[p.charset] + "\n" + s
	}
	_, err := io.WriteString(w, s)
	return err
}
