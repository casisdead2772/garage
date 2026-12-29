package imagemeta

import (
	"bytes"
	"encoding/binary"
)

const (
	markerSOI   = 0xD8
	markerEOI   = 0xD9
	markerSOS   = 0xDA
	markerAPP0  = 0xE0
	markerAPP1  = 0xE1
	markerAPP2  = 0xE2
	markerAPP14 = 0xEE
	markerAPP15 = 0xEF
	markerCOM   = 0xFE
)

var (
	exifHeader = []byte("Exif\x00\x00")
	jfifHeader = []byte("JFIF\x00")
	iccHeader  = []byte("ICC_PROFILE\x00")
	adobeName  = []byte("Adobe")
)

func stripJPEG(data []byte) ([]byte, error) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != markerSOI {
		return nil, ErrMalformed
	}
	var jfif []byte
	body := make([]byte, 0, len(data))
	orientation := uint16(normalOrientation)
	orientationSeen, scanSeen := false, false

	position := 2
	for {
		if position >= len(data) || data[position] != 0xFF {
			return nil, ErrMalformed
		}
		for position < len(data) && data[position] == 0xFF {
			position++
		}
		if position >= len(data) {
			return nil, ErrMalformed
		}
		marker := data[position]
		position++

		if marker == markerEOI {
			if !scanSeen {
				return nil, ErrMalformed
			}
			break // everything after the image is dropped
		}
		if marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7) {
			continue
		}
		if marker == 0x00 || marker == markerSOI || position+2 > len(data) {
			return nil, ErrMalformed
		}
		length := int(binary.BigEndian.Uint16(data[position:]))
		if length < 2 || position+length > len(data) {
			return nil, ErrMalformed
		}
		payload := data[position+2 : position+length]
		position += length

		switch {
		case marker == markerAPP0 && bytes.HasPrefix(payload, jfifHeader) && len(payload) >= 14:
			// Version and density stay, the thumbnail goes.
			if jfif == nil {
				jfif = append(bytes.Clone(payload[:12]), 0, 0)
			}
		case marker == markerAPP1 && bytes.HasPrefix(payload, exifHeader):
			if !orientationSeen {
				orientation, orientationSeen = readOrientation(payload[len(exifHeader):]), true
			}
		case marker == markerAPP2 && bytes.HasPrefix(payload, iccHeader):
			body = appendSegment(body, marker, payload)
		case marker == markerAPP14 && bytes.HasPrefix(payload, adobeName) && len(payload) >= 12:
			// Says how the colours are stored; without it some photos turn green.
			body = appendSegment(body, marker, payload[:12])
		case (marker >= markerAPP0 && marker <= markerAPP15) || marker == markerCOM:
			// Any other application data or a comment.
		case marker == markerSOS:
			scanSeen = true
			body = appendSegment(body, marker, payload)
			end := scanEnd(data, position)
			body = append(body, data[position:end]...)
			position = end
		default:
			body = appendSegment(body, marker, payload)
		}
	}

	output := make([]byte, 0, len(body)+64)
	output = append(output, 0xFF, markerSOI)
	if jfif != nil {
		output = appendSegment(output, markerAPP0, jfif)
	}
	if orientation != normalOrientation {
		output = appendSegment(output, markerAPP1, append(bytes.Clone(exifHeader), orientationTIFF(orientation)...))
	}
	output = append(output, body...)
	return append(output, 0xFF, markerEOI), nil
}

func appendSegment(output []byte, marker byte, payload []byte) []byte {
	output = append(output, 0xFF, marker)
	output = binary.BigEndian.AppendUint16(output, uint16(len(payload)+2))
	return append(output, payload...)
}

// scanEnd finds the first marker after compressed data. A stuffed zero and
// restart markers belong to the data.
func scanEnd(data []byte, position int) int {
	for ; position+1 < len(data); position++ {
		if data[position] != 0xFF {
			continue
		}
		next := data[position+1]
		if next != 0x00 && next != 0xFF && (next < 0xD0 || next > 0xD7) {
			return position
		}
	}
	return len(data)
}
