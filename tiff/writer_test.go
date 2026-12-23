// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tiff

import (
	"bytes"
	"image"
	"image/color"
	"io/ioutil"
	"os"
	"testing"
)

var roundtripTests = []struct {
	filename string
	opts     *Options
}{
	{"video-001.tiff", nil},
	{"video-001-16bit.tiff", nil},
	{"video-001-gray.tiff", nil},
	{"video-001-gray-16bit.tiff", nil},
	{"video-001-paletted.tiff", nil},
	{"bw-packbits.tiff", nil},
	{"video-001.tiff", &Options{Predictor: true}},
	{"video-001.tiff", &Options{Compression: Deflate}},
	{"video-001.tiff", &Options{Predictor: true, Compression: Deflate}},
}

func openImage(filename string) (image.Image, error) {
	f, err := os.Open(testdataDir + filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Decode(f)
}

func TestRoundtrip(t *testing.T) {
	for _, rt := range roundtripTests {
		img, err := openImage(rt.filename)
		if err != nil {
			t.Fatal(err)
		}

		out := new(bytes.Buffer)
		err = Encode(out, img, rt.opts)
		if err != nil {
			t.Fatal(err)
		}

		img2, err := Decode(&buffer{buf: out.Bytes()})
		if err != nil {
			t.Fatal(err)
		}
		compare(t, img, img2)
	}
}

// TestRoundtrip2 tests that encoding and decoding an image whose
// origin is not (0, 0) gives the same thing.
func TestRoundtrip2(t *testing.T) {
	m0 := image.NewRGBA(image.Rect(3, 4, 9, 8))
	for i := range m0.Pix {
		m0.Pix[i] = byte(i)
	}
	out := new(bytes.Buffer)
	if err := Encode(out, m0, nil); err != nil {
		t.Fatal(err)
	}
	m1, err := Decode(&buffer{buf: out.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	compare(t, m0, m1)
}

func TestEncodeSubImage(t *testing.T) {
	parent := image.Rect(0, 0, 10, 10)
	subRect := image.Rect(2, 3, 8, 10) // touches bottom edge with dx*bpp < stride

	pal := color.Palette{
		color.RGBA{0, 0, 0, 0xff},
		color.RGBA{0xff, 0, 0, 0xff},
		color.RGBA{0, 0xff, 0, 0xff},
		color.RGBA{0, 0, 0xff, 0xff},
	}

	makeImages := []struct {
		name string
		img  image.Image
	}{
		{"RGBA", func() image.Image {
			m := image.NewRGBA(parent)
			for i := range m.Pix {
				m.Pix[i] = byte(i)
			}
			return m.SubImage(subRect)
		}()},
		{"NRGBA", func() image.Image {
			m := image.NewNRGBA(parent)
			for i := range m.Pix {
				m.Pix[i] = byte(i)
			}
			return m.SubImage(subRect)
		}()},
		{"Gray", func() image.Image {
			m := image.NewGray(parent)
			for i := range m.Pix {
				m.Pix[i] = byte(i)
			}
			return m.SubImage(subRect)
		}()},
		{"Paletted", func() image.Image {
			m := image.NewPaletted(parent, pal)
			for i := range m.Pix {
				m.Pix[i] = byte(i % len(pal))
			}
			return m.SubImage(subRect)
		}()},
		{"Gray16", func() image.Image {
			m := image.NewGray16(parent)
			for i := range m.Pix {
				m.Pix[i] = byte(i)
			}
			return m.SubImage(subRect)
		}()},
		{"RGBA64", func() image.Image {
			m := image.NewRGBA64(parent)
			for i := range m.Pix {
				m.Pix[i] = byte(i)
			}
			return m.SubImage(subRect)
		}()},
		{"NRGBA64", func() image.Image {
			m := image.NewNRGBA64(parent)
			for i := range m.Pix {
				m.Pix[i] = byte(i)
			}
			return m.SubImage(subRect)
		}()},
	}

	for _, tc := range makeImages {
		for _, opt := range []*Options{nil, {Compression: Deflate}} {
			name := tc.name
			if opt != nil {
				name += "/Deflate"
			}
			t.Run(name, func(t *testing.T) {
				var out bytes.Buffer
				if err := Encode(&out, tc.img, opt); err != nil {
					t.Fatalf("Encode: %v", err)
				}
				got, err := Decode(bytes.NewReader(out.Bytes()))
				if err != nil {
					t.Fatalf("Decode: %v", err)
				}
				compare(t, tc.img, got)
			})
		}
	}
}

func TestUnsupported(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 1, 1))
	out := new(bytes.Buffer)
	err := Encode(out, img, &Options{Compression: LZW})
	if err == nil {
		t.Error("tiff.Encode(LZW): no error returned, expected an error")
	}
}

func benchmarkEncode(b *testing.B, name string, pixelSize int) {
	b.Helper()
	img, err := openImage(name)
	if err != nil {
		b.Fatal(err)
	}
	s := img.Bounds().Size()
	b.SetBytes(int64(s.X * s.Y * pixelSize))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Encode(ioutil.Discard, img, nil)
	}
}

func BenchmarkEncode(b *testing.B)         { benchmarkEncode(b, "video-001.tiff", 4) }
func BenchmarkEncodePaletted(b *testing.B) { benchmarkEncode(b, "video-001-paletted.tiff", 1) }
func BenchmarkEncodeGray(b *testing.B)     { benchmarkEncode(b, "video-001-gray.tiff", 1) }
func BenchmarkEncodeGray16(b *testing.B)   { benchmarkEncode(b, "video-001-gray-16bit.tiff", 2) }
func BenchmarkEncodeRGBA(b *testing.B)     { benchmarkEncode(b, "video-001.tiff", 4) }
func BenchmarkEncodeRGBA64(b *testing.B)   { benchmarkEncode(b, "video-001-16bit.tiff", 8) }
