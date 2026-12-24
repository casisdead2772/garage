// Package imagemeta removes metadata from uploaded photos without encoding
// them again: GPS position, camera data, comments, embedded thumbnails and
// anything hidden after the end of the image.
//
// Each format keeps only a list of known parts that are needed to draw the
// image, so unknown metadata is removed too. The orientation is the one value
// that survives: without it phone photos would be shown sideways.
package imagemeta

import (
	"encoding/binary"
	"errors"
)

// ErrMalformed means that the file has no complete image of the format.
var ErrMalformed = errors.New("malformed image")

// Strip cleans an image. The format is "jpg", "png" or "webp".
func Strip(format string, data []byte) ([]byte, error) {
	switch format {
	case "jpg":
		return stripJPEG(data)
	case "png":
		return stripPNG(data)
	case "webp":
		return stripWebP(data)
	default:
		return nil, errors.New("unsupported image format: " + format)
	}
}

const (
	orientationTag    = 0x0112
	normalOrientation = 1
)

// readOrientation returns the EXIF orientation from a TIFF block, or the normal
// one when it is missing or damaged.
func readOrientation(tiff []byte) uint16 {
	if len(tiff) < 8 {
		return normalOrientation
	}
	var order binary.ByteOrder
	switch string(tiff[:4]) {
	case "II*\x00":
		order = binary.LittleEndian
	case "MM\x00*":
		order = binary.BigEndian
	default:
		return normalOrientation
	}
	offset := uint64(order.Uint32(tiff[4:8]))
	size := uint64(len(tiff))
	if offset+2 > size {
		return normalOrientation
	}
	count := uint64(order.Uint16(tiff[offset:]))
	for index := range count {
		entry := offset + 2 + index*12
		if entry+12 > size {
			break
		}
		if order.Uint16(tiff[entry:]) != orientationTag || order.Uint16(tiff[entry+2:]) != 3 {
			continue
		}
		if value := order.Uint16(tiff[entry+8:]); value >= 1 && value <= 8 {
			return value
		}
		break
	}
	return normalOrientation
}

// orientationTIFF is an EXIF block with the orientation and nothing else.
func orientationTIFF(orientation uint16) []byte {
	block := []byte("MM\x00*\x00\x00\x00\x08") // header, the directory follows
	block = binary.BigEndian.AppendUint16(block, 1)
	block = binary.BigEndian.AppendUint16(block, orientationTag)
	block = binary.BigEndian.AppendUint16(block, 3) // SHORT
	block = binary.BigEndian.AppendUint32(block, 1)
	block = binary.BigEndian.AppendUint16(block, orientation)
	block = append(block, 0, 0)
	return binary.BigEndian.AppendUint32(block, 0) // no next directory
}
