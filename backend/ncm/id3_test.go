package ncm

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestAudioMetadataArtistNames(t *testing.T) {
	metadata := audioMetadata{
		Artist: [][]interface{}{{"歌手一", float64(1)}, {"歌手二", float64(2)}},
	}

	if got := metadata.artistNames(); got != "歌手一/歌手二" {
		t.Fatalf("artistNames() = %q", got)
	}
}

func TestWriteID3v23(t *testing.T) {
	metadata := audioMetadata{
		MusicName: "月光奏鸣曲",
		Artist:    [][]interface{}{{"SASIOVERLXRD"}},
		Album:     "测试专辑",
	}
	cover := []byte{0xff, 0xd8, 0xff, 0xd9}

	var output bytes.Buffer
	if err := writeID3v23(&output, metadata, cover); err != nil {
		t.Fatal(err)
	}

	data := output.Bytes()
	if !bytes.Equal(data[:6], []byte{'I', 'D', '3', 3, 0, 0}) {
		t.Fatalf("unexpected ID3 header: %v", data[:6])
	}

	frames := parseTestFrames(t, data[10:])
	for _, id := range []string{"TIT2", "TPE1", "TALB", "APIC"} {
		if _, ok := frames[id]; !ok {
			t.Errorf("missing %s frame", id)
		}
	}
	if !bytes.Contains(frames["APIC"], []byte("image/jpeg")) {
		t.Error("APIC frame does not contain the cover MIME type")
	}
	if !bytes.HasSuffix(frames["APIC"], cover) {
		t.Error("APIC frame does not contain the cover data")
	}
}

func TestEncodeSynchsafe(t *testing.T) {
	encoded := make([]byte, 4)
	encodeSynchsafe(encoded, 0x0fffffff)
	if !bytes.Equal(encoded, []byte{0x7f, 0x7f, 0x7f, 0x7f}) {
		t.Fatalf("encodeSynchsafe() = %v", encoded)
	}
}

func parseTestFrames(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	frames := make(map[string][]byte)
	for len(data) > 0 {
		if len(data) < 10 {
			t.Fatalf("truncated frame header: %d bytes", len(data))
		}
		size := int(binary.BigEndian.Uint32(data[4:8]))
		if len(data) < 10+size {
			t.Fatalf("truncated frame payload: want %d, got %d", size, len(data)-10)
		}
		frames[string(data[:4])] = data[10 : 10+size]
		data = data[10+size:]
	}
	return frames
}
