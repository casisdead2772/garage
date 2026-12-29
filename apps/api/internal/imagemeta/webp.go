package imagemeta

import (
	"bytes"
	"encoding/binary"
)

const (
	webpFlagEXIF = 0x08
	webpFlagXMP  = 0x04
	// An animation frame starts with its position, size and duration.
	webpFrameHeader = 16
)

type riffChunk struct {
	name    string
	payload []byte
}

func stripWebP(data []byte) ([]byte, error) {
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return nil, ErrMalformed
	}
	chunks, err := readRIFF(data[12:])
	if err != nil {
		return nil, err
	}

	output := append(make([]byte, 0, len(data)+64), data[:12]...)
	orientation := uint16(normalOrientation)
	flagsAt := 0
	imageSeen := false
	for _, chunk := range chunks {
		switch chunk.name {
		case "VP8X":
			if len(chunk.payload) < 10 || flagsAt != 0 {
				return nil, ErrMalformed
			}
			flagsAt = len(output) + 8
			output = appendRIFFChunk(output, chunk.name, chunk.payload[:10])
			output[flagsAt] &^= webpFlagEXIF | webpFlagXMP
		case "VP8 ", "VP8L":
			imageSeen = true
			output = appendRIFFChunk(output, chunk.name, chunk.payload)
		case "ALPH", "ANIM", "ICCP":
			output = appendRIFFChunk(output, chunk.name, chunk.payload)
		case "ANMF":
			frame, err := stripWebPFrame(chunk.payload)
			if err != nil {
				return nil, err
			}
			imageSeen = true
			output = appendRIFFChunk(output, chunk.name, frame)
		case "EXIF":
			// Some programs keep the JPEG prefix here.
			orientation = readOrientation(bytes.TrimPrefix(chunk.payload, exifHeader))
		}
	}
	if !imageSeen {
		return nil, ErrMalformed
	}
	// Only the extended format can hold EXIF, so only there it had any effect.
	if orientation != normalOrientation && flagsAt != 0 {
		output[flagsAt] |= webpFlagEXIF
		output = appendRIFFChunk(output, "EXIF", orientationTIFF(orientation))
	}
	binary.LittleEndian.PutUint32(output[4:], uint32(len(output)-8))
	return output, nil
}

func stripWebPFrame(payload []byte) ([]byte, error) {
	if len(payload) < webpFrameHeader {
		return nil, ErrMalformed
	}
	chunks, err := readRIFF(payload[webpFrameHeader:])
	if err != nil {
		return nil, err
	}
	frame := bytes.Clone(payload[:webpFrameHeader])
	for _, chunk := range chunks {
		if chunk.name == "ALPH" || chunk.name == "VP8 " || chunk.name == "VP8L" {
			frame = appendRIFFChunk(frame, chunk.name, chunk.payload)
		}
	}
	return frame, nil
}

func readRIFF(data []byte) ([]riffChunk, error) {
	var chunks []riffChunk
	for len(data) > 0 {
		if len(data) < 8 {
			return nil, ErrMalformed
		}
		size := uint64(binary.LittleEndian.Uint32(data[4:]))
		if size > uint64(len(data)-8) {
			return nil, ErrMalformed
		}
		chunks = append(chunks, riffChunk{name: string(data[:4]), payload: data[8 : 8+size]})
		data = data[8+size:]
		if size%2 == 1 && len(data) > 0 {
			data = data[1:]
		}
	}
	return chunks, nil
}

func appendRIFFChunk(output []byte, name string, payload []byte) []byte {
	output = append(output, name...)
	output = binary.LittleEndian.AppendUint32(output, uint32(len(payload)))
	output = append(output, payload...)
	if len(payload)%2 == 1 {
		output = append(output, 0)
	}
	return output
}
