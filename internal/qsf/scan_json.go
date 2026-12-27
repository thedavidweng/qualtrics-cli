package qsf

import (
	"bytes"
	"encoding/binary"
	"errors"
	"unicode/utf16"
	"unicode/utf8"
)

// scan* is a single-pass, zero-copy JSON scanner over byte slices. It walks
// the input exactly once per value, validating structure as it goes, and
// hands out sub-slices of the input instead of decoding into maps. Keys and
// string values are only decoded when a caller asks for them.

var errScanInvalidJSON = errors.New("invalid JSON")

func scanWS(d []byte, i int) int {
	for i < len(d) {
		switch d[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}

func scanStringEnd(d []byte, i int) int {
	j := i + 1
	for {
		k := bytes.IndexByte(d[j:], '"')
		if k < 0 {
			return -1
		}
		p := j + k
		n := 0
		for d[p-1-n] == '\\' {
			n++
		}
		if n%2 == 0 {
			if !scanValidStringContent(d[i+1 : p]) {
				return -1
			}
			return p + 1
		}
		j = p + 1
	}
}

func scanStringEndFast(d []byte, i int) int {
	j := i + 1
	for {
		k := bytes.IndexByte(d[j:], '"')
		if k < 0 {
			return -1
		}
		p := j + k
		n := 0
		for d[p-1-n] == '\\' {
			n++
		}
		if n%2 == 0 {
			return p + 1
		}
		j = p + 1
	}
}

// scanValidStringContent validates raw string content the way encoding/json
// does: no unescaped control characters and only valid escape sequences.
func scanValidStringContent(c []byte) bool {
	for len(c) > 0 {
		k := bytes.IndexByte(c, '\\')
		seg := c
		if k >= 0 {
			seg = c[:k]
		}
		if scanHasControlByte(seg) {
			return false
		}
		if k < 0 {
			return true
		}
		c = c[k+1:]
		if len(c) == 0 {
			return false
		}
		switch c[0] {
		case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
			c = c[1:]
		case 'u':
			if len(c) < 5 {
				return false
			}
			if _, ok := scanHex4(c[1:5]); !ok {
				return false
			}
			c = c[5:]
		default:
			return false
		}
	}
	return true
}

func scanTokenEnd(d []byte, i int) int {
	start := i
	for i < len(d) {
		switch d[i] {
		case ',', '}', ']', ' ', '\t', '\n', '\r':
			goto done
		default:
			i++
		}
	}
done:
	tok := d[start:i]
	switch string(tok) {
	case "true", "false", "null":
		return i
	}
	if scanValidNumber(tok) {
		return i
	}
	return -1
}

func scanTokenEndFast(d []byte, i int) int {
	for i < len(d) {
		switch d[i] {
		case ',', '}', ']', ' ', '\t', '\n', '\r':
			return i
		default:
			i++
		}
	}
	return i
}

func scanValidNumber(tok []byte) bool {
	i := 0
	if i < len(tok) && tok[i] == '-' {
		i++
	}
	if i >= len(tok) {
		return false
	}
	switch {
	case tok[i] == '0':
		i++
	case tok[i] >= '1' && tok[i] <= '9':
		for i < len(tok) && tok[i] >= '0' && tok[i] <= '9' {
			i++
		}
	default:
		return false
	}
	if i < len(tok) && tok[i] == '.' {
		i++
		if i >= len(tok) || tok[i] < '0' || tok[i] > '9' {
			return false
		}
		for i < len(tok) && tok[i] >= '0' && tok[i] <= '9' {
			i++
		}
	}
	if i < len(tok) && (tok[i] == 'e' || tok[i] == 'E') {
		i++
		if i < len(tok) && (tok[i] == '+' || tok[i] == '-') {
			i++
		}
		if i >= len(tok) || tok[i] < '0' || tok[i] > '9' {
			return false
		}
		for i < len(tok) && tok[i] >= '0' && tok[i] <= '9' {
			i++
		}
	}
	return i == len(tok)
}

// scanValueEnd returns the index just past the JSON value starting at or
// after i, or -1 when the bytes are not exactly one valid value followed by
// structural delimiters.
func scanValueEnd(d []byte, i int) int {
	i = scanWS(d, i)
	if i >= len(d) {
		return -1
	}
	switch d[i] {
	case '"':
		return scanStringEnd(d, i)
	case '{':
		i++
		i = scanWS(d, i)
		if i < len(d) && d[i] == '}' {
			return i + 1
		}
		for {
			i = scanWS(d, i)
			if i >= len(d) || d[i] != '"' {
				return -1
			}
			i = scanStringEnd(d, i)
			if i < 0 {
				return -1
			}
			i = scanWS(d, i)
			if i >= len(d) || d[i] != ':' {
				return -1
			}
			i = scanValueEnd(d, i+1)
			if i < 0 {
				return -1
			}
			i = scanWS(d, i)
			if i >= len(d) {
				return -1
			}
			if d[i] == ',' {
				i++
				continue
			}
			if d[i] == '}' {
				return i + 1
			}
			return -1
		}
	case '[':
		i++
		i = scanWS(d, i)
		if i < len(d) && d[i] == ']' {
			return i + 1
		}
		for {
			i = scanValueEnd(d, i)
			if i < 0 {
				return -1
			}
			i = scanWS(d, i)
			if i >= len(d) {
				return -1
			}
			if d[i] == ',' {
				i++
				continue
			}
			if d[i] == ']' {
				return i + 1
			}
			return -1
		}
	}
	return scanTokenEnd(d, i)
}

// scanDoc validates that d is exactly one JSON value plus trailing whitespace.
func scanDoc(d []byte) error {
	i := scanWS(d, 0)
	end := scanValueEnd(d, i)
	if end < 0 || scanWS(d, end) != len(d) {
		return errScanInvalidJSON
	}
	return nil
}

// scanFields iterates the entries of a JSON object value, passing each key's
// raw quoted content and each value's exact slice to fn. Iteration stops when
// fn returns false. It reports false when obj is malformed; a non-object
// input yields no calls and false.
func scanFields(obj []byte, fn func(key, val []byte) bool) bool {
	i := scanWS(obj, 0)
	if i >= len(obj) || obj[i] != '{' {
		return false
	}
	i++
	i = scanWS(obj, i)
	if i < len(obj) && obj[i] == '}' {
		return scanWS(obj, i+1) == len(obj)
	}
	for {
		i = scanWS(obj, i)
		if i >= len(obj) || obj[i] != '"' {
			return false
		}
		keyEnd := scanStringEnd(obj, i)
		if keyEnd < 0 {
			return false
		}
		key := obj[i+1 : keyEnd-1]
		i = scanWS(obj, keyEnd)
		if i >= len(obj) || obj[i] != ':' {
			return false
		}
		valStart := scanWS(obj, i+1)
		valEnd := scanValueEnd(obj, valStart)
		if valEnd < 0 {
			return false
		}
		if !fn(key, obj[valStart:valEnd]) {
			return true
		}
		i = scanWS(obj, valEnd)
		if i >= len(obj) {
			return false
		}
		if obj[i] == ',' {
			i++
			continue
		}
		return obj[i] == '}' && scanWS(obj, i+1) == len(obj)
	}
}

// scanItems iterates the entries of a JSON array value, passing each entry's
// exact slice to fn until fn returns false. It reports false when arr is not
// a well-formed array.
func scanItems(arr []byte, fn func(val []byte) bool) bool {
	i := scanWS(arr, 0)
	if i >= len(arr) || arr[i] != '[' {
		return false
	}
	i++
	i = scanWS(arr, i)
	if i < len(arr) && arr[i] == ']' {
		return scanWS(arr, i+1) == len(arr)
	}
	for {
		i = scanWS(arr, i)
		valEnd := scanValueEnd(arr, i)
		if valEnd < 0 {
			return false
		}
		if !fn(arr[i:valEnd]) {
			return true
		}
		i = scanWS(arr, valEnd)
		if i >= len(arr) {
			return false
		}
		if arr[i] == ',' {
			i++
			continue
		}
		return arr[i] == ']' && scanWS(arr, i+1) == len(arr)
	}
}

const jsonHexDigits = "0123456789abcdef"

func appendJSONString(dst []byte, src string) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(src); {
		if b := src[i]; b < utf8.RuneSelf {
			if b >= 0x20 && b != '"' && b != '\\' && b != '<' && b != '>' && b != '&' {
				i++
				continue
			}
			dst = append(dst, src[start:i]...)
			switch b {
			case '\\', '"':
				dst = append(dst, '\\', b)
			case '\b':
				dst = append(dst, '\\', 'b')
			case '\f':
				dst = append(dst, '\\', 'f')
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			default:
				dst = append(dst, '\\', 'u', '0', '0', jsonHexDigits[b>>4], jsonHexDigits[b&0xF])
			}
			i++
			start = i
			continue
		}
		c, size := utf8.DecodeRuneInString(src[i:])
		if c == utf8.RuneError && size == 1 {
			dst = append(dst, src[start:i]...)
			dst = append(dst, "\ufffd"...)
			i += size
			start = i
			continue
		}
		if c == '\u2028' || c == '\u2029' {
			dst = append(dst, src[start:i]...)
			dst = append(dst, '\\', 'u', '2', '0', '2', jsonHexDigits[c&0xF])
			i += size
			start = i
			continue
		}
		i += size
	}
	dst = append(dst, src[start:]...)
	dst = append(dst, '"')
	return dst
}

// scanUnescape decodes a JSON string's quoted content.
func scanUnescape(content []byte) (string, bool) {
	if bytes.IndexByte(content, '\\') < 0 {
		return string(content), true
	}
	out := make([]byte, 0, len(content))
	for i := 0; i < len(content); i++ {
		c := content[i]
		if c != '\\' {
			out = append(out, c)
			continue
		}
		i++
		if i >= len(content) {
			return "", false
		}
		switch content[i] {
		case '"':
			out = append(out, '"')
		case '\\':
			out = append(out, '\\')
		case '/':
			out = append(out, '/')
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'u':
			if i+4 >= len(content) {
				return "", false
			}
			r, ok := scanHex4(content[i+1 : i+5])
			if !ok {
				return "", false
			}
			i += 4
			if utf16.IsSurrogate(r) && i+6 < len(content) && content[i+1] == '\\' && content[i+2] == 'u' {
				r2, ok2 := scanHex4(content[i+3 : i+7])
				if ok2 {
					if dec := utf16.DecodeRune(r, r2); dec != utf8.RuneError {
						r = dec
						i += 6
					}
				}
			}
			out = utf8.AppendRune(out, r)
		default:
			return "", false
		}
	}
	return string(out), true
}

func scanHex4(d []byte) (rune, bool) {
	var v rune
	for _, c := range d {
		v <<= 4
		switch {
		case c >= '0' && c <= '9':
			v += rune(c - '0')
		case c >= 'a' && c <= 'f':
			v += rune(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v += rune(c-'A') + 10
		default:
			return 0, false
		}
	}
	return v, true
}

// scanKeyEqual reports whether the raw quoted key content equals want after
// unescaping, without allocating in the common no-escape case.
func scanKeyEqual(raw []byte, want string) bool {
	if bytes.IndexByte(raw, '\\') < 0 {
		return string(raw) == want
	}
	s, ok := scanUnescape(raw)
	return ok && s == want
}

// scanStr decodes a JSON string value. It reports false when val is not a
// string, matching the loose-shape contract that non-string values read as "".
func scanStr(val []byte) (string, bool) {
	i := scanWS(val, 0)
	if i >= len(val) || val[i] != '"' {
		return "", false
	}
	end := scanStringEnd(val, i)
	if end != len(val) {
		return "", false
	}
	return scanUnescape(val[i+1 : end-1])
}

// scanFormatValue appends the value starting at d[i] to dst, re-indented with
// two spaces per depth, copying string and number tokens verbatim. It returns
// the index just past the value. The input must be valid JSON.
func scanFormatValue(dst, d []byte, i, depth int) (out []byte, end int) {
	i = scanWS(d, i)
	switch d[i] {
	case '"':
		end := scanStringEndFast(d, i)
		return append(dst, d[i:end]...), end
	case '{':
		i = scanWS(d, i+1)
		if d[i] == '}' {
			return append(dst, '{', '}'), i + 1
		}
		dst = append(dst, '{', '\n')
		for {
			i = scanWS(d, i)
			keyEnd := scanStringEndFast(d, i)
			dst = appendIndentN(dst, depth+1)
			dst = append(dst, d[i:keyEnd]...)
			dst = append(dst, ':', ' ')
			i = scanWS(d, keyEnd)
			i++ // ':'
			dst, i = scanFormatValue(dst, d, i, depth+1)
			i = scanWS(d, i)
			if d[i] == ',' {
				dst = append(dst, ',', '\n')
				i++
				continue
			}
			dst = append(dst, '\n')
			dst = appendIndentN(dst, depth)
			return append(dst, '}'), i + 1
		}
	case '[':
		i = scanWS(d, i+1)
		if d[i] == ']' {
			return append(dst, '[', ']'), i + 1
		}
		dst = append(dst, '[', '\n')
		for {
			dst = appendIndentN(dst, depth+1)
			dst, i = scanFormatValue(dst, d, i, depth+1)
			i = scanWS(d, i)
			if d[i] == ',' {
				dst = append(dst, ',', '\n')
				i++
				continue
			}
			dst = append(dst, '\n')
			dst = appendIndentN(dst, depth)
			return append(dst, ']'), i + 1
		}
	}
	end = scanTokenEndFast(d, i)
	return append(dst, d[i:end]...), end
}

// scanHasControlByte reports whether c holds a byte below 0x20, testing eight
// bytes per step: control bytes are exactly those with the top three bits
// clear, so masking with 0xE0 per lane turns the check into a zero-byte test.
func scanHasControlByte(c []byte) bool {
	for len(c) >= 8 {
		x := binary.LittleEndian.Uint64(c)
		y := x & 0xE0E0E0E0E0E0E0E0
		if (y-0x0101010101010101)&^y&0x8080808080808080 != 0 {
			return true
		}
		c = c[8:]
	}
	for _, b := range c {
		if b < 0x20 {
			return true
		}
	}
	return false
}

const indentSpaces = "                                                                "

func appendIndentN(dst []byte, depth int) []byte {
	n := depth * 2
	for n >= len(indentSpaces) {
		dst = append(dst, indentSpaces...)
		n -= len(indentSpaces)
	}
	return append(dst, indentSpaces[:n]...)
}
