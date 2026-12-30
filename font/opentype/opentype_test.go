// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package opentype

import (
	"encoding/binary"
	"image"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

var (
	regular font.Face
)

func init() {
	font, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		panic(err)
	}

	regular, err = NewFace(font, defaultFaceOptions())
	if err != nil {
		panic(err)
	}
}

var runeTests = []struct {
	r       rune
	advance fixed.Int26_6
	dr      image.Rectangle
}{
	{' ', 213, image.Rect(0, 0, 0, 0)},
	{'A', 512, image.Rect(0, -9, 8, 0)},
	{'Á', 512, image.Rect(0, -12, 8, 0)},
	{'Æ', 768, image.Rect(0, -9, 12, 0)},
	{'i', 189, image.Rect(0, -9, 3, 0)},
	{'x', 384, image.Rect(0, -7, 6, 0)},
}

func TestFaceGlyphAdvance(t *testing.T) {
	for _, test := range runeTests {
		got, ok := regular.GlyphAdvance(test.r)
		if !ok {
			t.Errorf("could not get glyph advance width for %q", test.r)
			continue
		}

		if got != test.advance {
			t.Errorf("%q: glyph advance width=%d. want=%d", test.r, got, test.advance)
			continue
		}
	}
}

func TestFaceGlyphBounds(t *testing.T) {
	for _, test := range runeTests {
		bounds, advance, ok := regular.GlyphBounds(test.r)
		if !ok {
			t.Errorf("could not get glyph bounds for %q", test.r)
			continue
		}

		// bounds must fit inside the draw rect.
		testFixedBounds := fixed.R(test.dr.Min.X, test.dr.Min.Y,
			test.dr.Max.X, test.dr.Max.Y)
		if !bounds.In(testFixedBounds) {
			t.Errorf("%q: glyph bounds %v must be inside %v", test.r, bounds, testFixedBounds)
			continue
		}
		if advance != test.advance {
			t.Errorf("%q: glyph advance width=%d. want=%d", test.r, advance, test.advance)
			continue
		}
	}
}

func TestFaceGlyph(t *testing.T) {
	dot := image.Pt(200, 500)
	fixedDot := fixed.P(dot.X, dot.Y)

	for _, test := range runeTests {
		dr, mask, maskp, advance, ok := regular.Glyph(fixedDot, test.r)
		if !ok {
			t.Errorf("could not get glyph for %q", test.r)
			continue
		}
		if got, want := dr, test.dr.Add(dot); got != want {
			t.Errorf("%q: glyph draw rectangle=%d. want=%d", test.r, got, want)
			continue
		}
		if got, want := mask.Bounds(), image.Rect(0, 0, dr.Dx(), dr.Dy()); got != want {
			t.Errorf("%q: glyph mask rectangle=%d. want=%d", test.r, got, want)
			continue
		}
		if maskp != (image.Point{}) {
			t.Errorf("%q: glyph maskp=%d. want=%d", test.r, maskp, image.Point{})
			continue
		}
		if advance != test.advance {
			t.Errorf("%q: glyph advance width=%d. want=%d", test.r, advance, test.advance)
			continue
		}
	}
}

func BenchmarkFaceGlyph(b *testing.B) {
	fixedDot := fixed.P(200, 500)
	r := 'A'

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _, _, ok := regular.Glyph(fixedDot, r)
		if !ok {
			b.Fatalf("could not get glyph for %q", r)
		}
	}
}

func TestFaceKern(t *testing.T) {
	// FIXME(sbinet) there is no kerning with gofont/goregular
	for _, test := range []struct {
		r1, r2 rune
		want   fixed.Int26_6
	}{
		{'A', 'A', 0},
		{'A', 'V', 0},
		{'V', 'A', 0},
		{'A', 'v', 0},
		{'W', 'a', 0},
		{'W', 'i', 0},
		{'Y', 'i', 0},
		{'f', '(', 0},
		{'f', 'f', 0},
		{'f', 'i', 0},
		{'T', 'a', 0},
		{'T', 'e', 0},
	} {
		got := regular.Kern(test.r1, test.r2)
		if got != test.want {
			t.Errorf("(%q, %q): glyph kerning=%d. want=%d", test.r1, test.r2, got, test.want)
			continue
		}
	}
}

func TestFaceKernScaled(t *testing.T) {
	base := goregular.TTF
	f, err := sfnt.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	a, err := f.GlyphIndex(&buf, 'A')
	if err != nil {
		t.Fatal(err)
	}
	v, err := f.GlyphIndex(&buf, 'V')
	if err != nil {
		t.Fatal(err)
	}
	kern := []byte{
		0, 0,
		0, 1,
		0, 0,
		0, 20,
		0, 1,
		0, 1,
		0, 6, 0, 0, 0, 0,
		byte(a >> 8), byte(a),
		byte(v >> 8), byte(v),
		0xff, 0x80,
	}

	numTables := int(binary.BigEndian.Uint16(base[4:6]))
	dirEnd := 12 + 16*numTables
	kernOffset := (len(base) + 16 + 3) &^ 3
	data := make([]byte, kernOffset+len(kern))
	copy(data, base[:12])
	binary.BigEndian.PutUint16(data[4:6], uint16(numTables+1))
	const kernIndex = 9
	for i := 0; i < numTables; i++ {
		j := i
		if i >= kernIndex {
			j++
		}
		record := data[12+16*j : 28+16*j]
		copy(record, base[12+16*i:28+16*i])
		binary.BigEndian.PutUint32(record[8:12], binary.BigEndian.Uint32(record[8:12])+16)
	}
	record := data[12+16*kernIndex : 28+16*kernIndex]
	copy(record, "kern")
	binary.BigEndian.PutUint32(record[8:12], uint32(kernOffset))
	binary.BigEndian.PutUint32(record[12:16], uint32(len(kern)))
	copy(data[dirEnd+16:], base[dirEnd:])
	copy(data[kernOffset:], kern)

	kerned, err := sfnt.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		size float64
		want fixed.Int26_6
	}{
		{12, -48},
		{24, -96},
	} {
		face, err := NewFace(kerned, &FaceOptions{Size: test.size, DPI: 72})
		if err != nil {
			t.Fatal(err)
		}
		got := face.Kern('A', 'V')
		if got != test.want {
			t.Errorf("size=%v: glyph kerning=%d. want=%d", test.size, got, test.want)
		}
	}
}

func TestFaceMetrics(t *testing.T) {
	want := font.Metrics{Height: 888, Ascent: 726, Descent: 162, XHeight: 407, CapHeight: 555,
		CaretSlope: image.Point{X: 0, Y: 1}}
	got := regular.Metrics()
	if got != want {
		t.Fatalf("metrics failed. got=%#v. want=%#v", got, want)
	}
}
