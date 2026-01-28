package parser

import (
	io2 "io"
	"unicode"

	"github.com/Kalyan-Rubrik/sql-parser/charset"
)

type reader struct {
	s io2.ReadSeeker
	p Pos
	l int
}

func (r *reader) eof() bool {
	return r.p.Offset >= r.l
}

// peek() peeks a rune from underlying reader.
// if reader meets EOF, it will return 0. to distinguish from
// the real 0, the caller should call r.eof() again to check.
func (r *reader) peek() byte {
	if r.eof() {
		return 0
	}
	return r.readByteAtCurrentOffset()
}

func (r *reader) readByteAtOffset(offset int) byte {
	_, err := r.s.Seek(int64(offset), io2.SeekStart)
	if err != nil {
		return 0
	}
	var buf [1]byte
	_, err = r.s.Read(buf[:])
	if err != nil {
		return 0
	}
	return buf[0]
}

func (r *reader) readByteAtCurrentOffset() byte {
	return r.readByteAtOffset(r.p.Offset)
}

// inc increase the position offset of the reader.
// peek must be called before calling inc!
func (r *reader) inc() {
	if r.readByteAtCurrentOffset() == '\n' {
		r.p.Line++
		r.p.Col = 0
	}
	r.p.Offset++
	r.p.Col++
}

func (r *reader) incN(n int) {
	for range n {
		r.inc()
	}
}

func (r *reader) readByte() (ch byte) {
	ch = r.peek()
	if r.eof() {
		return
	}
	r.inc()
	return
}

func (r *reader) pos() Pos {
	return r.p
}

func (r *reader) updatePos(pos Pos) {
	r.p = pos
}

func (r *reader) readTillEndFrom(offset int) string {
	_, err := r.s.Seek(int64(offset), io2.SeekStart)
	if err != nil {
		return ""
	}
	buf := make([]byte, r.l-offset)
	n, err := r.s.Read(buf)
	if err != nil {
		return ""
	}
	return string(buf[:n])
}

func (r *reader) readTillEnd() string {
	return r.readTillEndFrom(r.p.Offset)
}

func (r *reader) data(from *Pos) string {
	_, err := r.s.Seek(int64(from.Offset), io2.SeekStart)
	if err != nil {
		return ""
	}
	buf := make([]byte, r.p.Offset-from.Offset)
	n, err := r.s.Read(buf)
	if err != nil {
		return ""
	}
	return string(buf[:n])
}

func (r *reader) dataInRange(start, end int) string {
	_, err := r.s.Seek(int64(start), io2.SeekStart)
	if err != nil {
		return ""
	}
	buf := make([]byte, end-start)
	n, err := r.s.Read(buf)
	if err != nil {
		return ""
	}
	return string(buf[:n])
}

func (r *reader) incAsLongAs(fn func(b byte) bool) byte {
	for {
		ch := r.peek()
		if !fn(ch) {
			return ch
		}
		if r.eof() {
			return 0
		}
		r.inc()
	}
}

// skipRune skip mb character, return true indicate something has been skipped.
func (r *reader) skipRune(enc charset.Encoding) bool {
	if r.readByteAtCurrentOffset() <= unicode.MaxASCII {
		return false
	}
	c := enc.MbLen(r.readTillEnd())
	r.incN(c)
	return c > 0
}
