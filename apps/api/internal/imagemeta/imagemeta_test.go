package imagemeta

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

const secret = "GPS 52.2297 21.0122"

// cameraTIFF has the orientation next to a text that must disappear.
func cameraTIFF(orientation uint16) []byte {
	block := []byte("II*\x00\x08\x00\x00\x00")
	block = binary.LittleEndian.AppendUint16(block, 2)
	for _, entry := range [][3]uint32{{0x010F, 2, uint32(len(secret))}, {orientationTag, 3, 1}} {
		block = binary.LittleEndian.AppendUint16(block, uint16(entry[0]))
		block = binary.LittleEndian.AppendUint16(block, uint16(entry[1]))
		block = binary.LittleEndian.AppendUint32(block, entry[2])
		if entry[0] == orientationTag {
			block = binary.LittleEndian.AppendUint32(block, uint32(orientation))
		} else {
			block = binary.LittleEndian.AppendUint32(block, 38)
		}
	}
	block = binary.LittleEndian.AppendUint32(block, 0)
	return append(block, secret...)
}

func testImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 24, 16))
	for x := range 24 {
		for y := range 16 {
			img.Set(x, y, color.RGBA{R: uint8(x * 10), G: uint8(y * 15), B: 90, A: 255})
		}
	}
	return img
}

func assertClean(t *testing.T, data []byte) {
	t.Helper()
	for _, leak := range []string{secret, "GPS", "hidden", "http://ns.adobe.com"} {
		if bytes.Contains(data, []byte(leak)) {
			t.Fatalf("cleaned image still contains %q", leak)
		}
	}
}

func assertSamePixels(t *testing.T, before, after []byte, decode func([]byte) (image.Image, error)) {
	t.Helper()
	expected, err := decode(before)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := decode(after)
	if err != nil {
		t.Fatalf("decode cleaned image: %v", err)
	}
	for x := range 24 {
		for y := range 16 {
			if expected.At(x, y) != actual.At(x, y) {
				t.Fatalf("pixel %d,%d changed", x, y)
			}
		}
	}
}

func dirtyJPEG(t *testing.T, orientation uint16) []byte {
	t.Helper()
	var clean bytes.Buffer
	if err := jpeg.Encode(&clean, testImage(), nil); err != nil {
		t.Fatal(err)
	}
	jfif := append([]byte("JFIF\x00\x01\x02\x01\x00\x48\x00\x48\x01\x01"), "hid"...)
	dirty := []byte{0xFF, markerSOI}
	dirty = appendSegment(dirty, markerAPP0, jfif)
	dirty = appendSegment(dirty, markerAPP1, append(bytes.Clone(exifHeader), cameraTIFF(orientation)...))
	dirty = appendSegment(dirty, markerAPP1, []byte("http://ns.adobe.com/xap/1.0/\x00"+secret))
	dirty = appendSegment(dirty, markerAPP2, append(bytes.Clone(iccHeader), "\x01\x01profile"...))
	dirty = appendSegment(dirty, 0xED, []byte("Photoshop 3.0\x00"+secret))
	dirty = appendSegment(dirty, markerCOM, []byte(secret))
	dirty = append(dirty, clean.Bytes()[2:]...)
	return append(dirty, "hidden second image "+secret...)
}

func TestStripJPEG(t *testing.T) {
	decode := func(data []byte) (image.Image, error) { return jpeg.Decode(bytes.NewReader(data)) }
	for _, orientation := range []uint16{1, 6, 8} {
		dirty := dirtyJPEG(t, orientation)
		cleaned, err := Strip("jpg", dirty)
		if err != nil {
			t.Fatal(err)
		}
		assertClean(t, cleaned)
		assertSamePixels(t, dirty, cleaned, decode)
		if !bytes.Contains(cleaned, []byte("profile")) {
			t.Fatal("colour profile was lost")
		}
		at := bytes.Index(cleaned, exifHeader)
		if orientation == 1 {
			if at >= 0 {
				t.Fatal("normal orientation needs no EXIF")
			}
			continue
		}
		if at < 0 || readOrientation(cleaned[at+len(exifHeader):]) != orientation {
			t.Fatalf("orientation %d was lost", orientation)
		}
	}
}

func TestStripPNG(t *testing.T) {
	var clean bytes.Buffer
	if err := png.Encode(&clean, testImage()); err != nil {
		t.Fatal(err)
	}
	same, err := Strip("png", clean.Bytes())
	if err != nil || !bytes.Equal(same, clean.Bytes()) {
		t.Fatalf("clean image changed: %v", err)
	}

	const headerEnd = 8 + 25
	dirty := bytes.Clone(clean.Bytes()[:headerEnd])
	dirty = appendPNGChunk(dirty, "tEXt", []byte("Comment\x00"+secret))
	dirty = appendPNGChunk(dirty, "eXIf", cameraTIFF(6))
	dirty = appendPNGChunk(dirty, "prVt", []byte(secret))
	dirty = append(dirty, clean.Bytes()[headerEnd:]...)
	dirty = append(dirty, "hidden "+secret...)

	cleaned, err := Strip("png", dirty)
	if err != nil {
		t.Fatal(err)
	}
	assertClean(t, cleaned)
	assertSamePixels(t, dirty, cleaned, func(data []byte) (image.Image, error) { return png.Decode(bytes.NewReader(data)) })
	at := bytes.Index(cleaned, []byte("eXIf"))
	if at < 0 || at > bytes.Index(cleaned, []byte("IDAT")) || readOrientation(cleaned[at+4:]) != 6 {
		t.Fatal("orientation was lost")
	}
}

func TestStripWebP(t *testing.T) {
	simple, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	same, err := Strip("webp", simple)
	if err != nil || !bytes.Equal(same, simple) {
		t.Fatalf("clean image changed: %v", err)
	}

	frame := append(make([]byte, webpFrameHeader), simple[12:]...)
	frame = appendRIFFChunk(frame, "junk", []byte(secret))
	dirty := append([]byte("RIFF\x00\x00\x00\x00WEBP"), 0)[:12]
	dirty = appendRIFFChunk(dirty, "VP8X", []byte{webpFlagEXIF | webpFlagXMP | 0x02, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	dirty = appendRIFFChunk(dirty, "ANIM", make([]byte, 6))
	dirty = appendRIFFChunk(dirty, "ANMF", frame)
	dirty = appendRIFFChunk(dirty, "EXIF", append(bytes.Clone(exifHeader), cameraTIFF(8)...))
	dirty = appendRIFFChunk(dirty, "XMP ", []byte("http://ns.adobe.com "+secret))
	binary.LittleEndian.PutUint32(dirty[4:], uint32(len(dirty)-8))

	cleaned, err := Strip("webp", dirty)
	if err != nil {
		t.Fatal(err)
	}
	assertClean(t, cleaned)
	chunks, err := readRIFF(cleaned[12:])
	if err != nil {
		t.Fatal(err)
	}
	last := chunks[len(chunks)-1]
	if chunks[0].payload[0] != webpFlagEXIF|0x02 || last.name != "EXIF" || readOrientation(last.payload) != 8 {
		t.Fatalf("unexpected cleaned chunks: %+v", chunks)
	}
	if int(binary.LittleEndian.Uint32(cleaned[4:]))+8 != len(cleaned) {
		t.Fatal("RIFF size is wrong")
	}
}

func TestStripRejectsIncompleteImages(t *testing.T) {
	photo := dirtyJPEG(t, 6)
	end := bytes.LastIndex(photo, []byte{0xFF, markerEOI})
	var picture bytes.Buffer
	if err := png.Encode(&picture, testImage()); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		format string
		data   []byte
	}{
		{"jpg", nil}, {"jpg", photo[:end]}, {"jpg", photo[:40]},
		{"png", picture.Bytes()[:picture.Len()-12]}, {"png", picture.Bytes()[:20]},
		{"webp", []byte("RIFF\x04\x00\x00\x00WEBP")}, {"webp", []byte("RIFF\xff\x00\x00\x00WEBPVP8 \xff\xff\xff\xff")},
	} {
		if _, err := Strip(test.format, test.data); !errors.Is(err, ErrMalformed) {
			t.Errorf("Strip(%s, %d bytes) error = %v", test.format, len(test.data), err)
		}
	}
}

func FuzzStrip(f *testing.F) {
	f.Add([]byte{0xFF, markerSOI, 0xFF, markerSOS, 0, 2, 1, 0xFF, markerEOI})
	f.Add([]byte("RIFF\x0c\x00\x00\x00WEBPVP8X\x00\x00\x00\x00"))
	f.Add(append(bytes.Clone(pngSignature), 0, 0, 0, 0))
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, format := range []string{"jpg", "png", "webp"} {
			cleaned, err := Strip(format, data)
			if err != nil {
				continue
			}
			again, err := Strip(format, cleaned)
			if err != nil || !bytes.Equal(cleaned, again) {
				t.Fatalf("%s: cleaning is not stable: %v", format, err)
			}
		}
	})
}
