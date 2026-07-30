package ncm

import (
	"encoding/binary"
	"io"
	"net/http"
	"strings"
	"unicode/utf16"
)

type audioMetadata struct {
	MusicName string          `json:"musicName"`
	Artist    [][]interface{} `json:"artist"`
	Album     string          `json:"album"`
	Format    string          `json:"format"`
}

func (m audioMetadata) artistNames() string {
	names := make([]string, 0, len(m.Artist))
	for _, artist := range m.Artist {
		if len(artist) == 0 {
			continue
		}
		if name, ok := artist[0].(string); ok && name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, "/")
}

func writeID3v23(writer io.Writer, metadata audioMetadata, cover []byte) error {
	var frames []byte
	frames = append(frames, textFrame("TIT2", metadata.MusicName)...)
	frames = append(frames, textFrame("TPE1", metadata.artistNames())...)
	frames = append(frames, textFrame("TALB", metadata.Album)...)
	frames = append(frames, pictureFrame(cover)...)

	if len(frames) == 0 {
		return nil
	}

	header := []byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, 0}
	encodeSynchsafe(header[6:], len(frames))
	if _, err := writer.Write(header); err != nil {
		return err
	}
	_, err := writer.Write(frames)
	return err
}

func textFrame(id, value string) []byte {
	if value == "" {
		return nil
	}

	encoded := utf16.Encode([]rune(value))
	payload := make([]byte, 3+len(encoded)*2)
	payload[0] = 1
	payload[1] = 0xff
	payload[2] = 0xfe
	for index, character := range encoded {
		binary.LittleEndian.PutUint16(payload[3+index*2:], character)
	}
	return id3Frame(id, payload)
}

func pictureFrame(cover []byte) []byte {
	if len(cover) == 0 {
		return nil
	}

	mimeType := http.DetectContentType(cover)
	payload := make([]byte, 0, len(cover)+len(mimeType)+4)
	payload = append(payload, 0)
	payload = append(payload, mimeType...)
	payload = append(payload, 0, 3, 0)
	payload = append(payload, cover...)
	return id3Frame("APIC", payload)
}

func id3Frame(id string, payload []byte) []byte {
	frame := make([]byte, 10+len(payload))
	copy(frame, id)
	binary.BigEndian.PutUint32(frame[4:], uint32(len(payload)))
	copy(frame[10:], payload)
	return frame
}

func encodeSynchsafe(target []byte, size int) {
	target[0] = byte((size >> 21) & 0x7f)
	target[1] = byte((size >> 14) & 0x7f)
	target[2] = byte((size >> 7) & 0x7f)
	target[3] = byte(size & 0x7f)
}
