package imagemeta

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
)

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// pngChunks are needed to draw the image. Text, time, EXIF and private chunks
// are not listed and therefore removed.
var pngChunks = map[string]bool{
	"IHDR": true, "PLTE": true, "IDAT": true, "tRNS": true,
	"gAMA": true, "cHRM": true, "sRGB": true, "iCCP": true, "sBIT": true,
	"cICP": true, "mDCV": true, "cLLI": true, "bKGD": true, "pHYs": true,
	"acTL": true, "fcTL": true, "fdAT": true,
}

func stripPNG(data []byte) ([]byte, error) {
	if !bytes.HasPrefix(data, pngSignature) {
		return nil, ErrMalformed
	}
	output := append(make([]byte, 0, len(data)+64), pngSignature...)
	orientation := uint16(normalOrientation)
	imageStart := 0
	position := len(pngSignature)
	for {
		if position+12 > len(data) {
			return nil, ErrMalformed
		}
		length := uint64(binary.BigEndian.Uint32(data[position:]))
		end := uint64(position) + 12 + length
		if end > uint64(len(data)) {
			return nil, ErrMalformed
		}
		chunk := data[position:end]
		name := string(chunk[4:8])
		position = int(end)
		if name == "IEND" {
			break
		}
		if name == "eXIf" {
			orientation = readOrientation(chunk[8 : len(chunk)-4])
		}
		if name == "IDAT" && imageStart == 0 {
			imageStart = len(output)
		}
		if pngChunks[name] {
			output = append(output, chunk...)
		}
	}
	if imageStart == 0 {
		return nil, ErrMalformed
	}
	if orientation != normalOrientation {
		tail := bytes.Clone(output[imageStart:])
		output = appendPNGChunk(output[:imageStart], "eXIf", orientationTIFF(orientation))
		output = append(output, tail...)
	}
	return appendPNGChunk(output, "IEND", nil), nil
}

func appendPNGChunk(output []byte, name string, payload []byte) []byte {
	output = binary.BigEndian.AppendUint32(output, uint32(len(payload)))
	start := len(output)
	output = append(output, name...)
	output = append(output, payload...)
	return binary.BigEndian.AppendUint32(output, crc32.ChecksumIEEE(output[start:]))
}
