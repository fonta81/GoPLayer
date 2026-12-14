package audio

import (
	"bufio"
	"os"
	"path/filepath"
	"testing"

	"github.com/tphakala/go-opus/opus"
)

func TestOpusLengthScanAccountsAudioPacket(t *testing.T) {
	packet, pageIndex := firstOpusAudioPacket(t)
	if pageIndex != 2 {
		t.Fatalf("first audio packet page = %d, want 2", pageIndex)
	}

	packetDuration, err := opus.PacketDuration(packet)
	if err != nil {
		t.Fatalf("packet duration: %v", err)
	}
	granule := int64(packetDuration + 24)
	scan := opusLengthScan{firstAudioPage: -1}
	for i := 0; i < 2; i++ {
		if err := scan.addPacket(nil, i, 0); err != nil {
			t.Fatalf("add header packet %d: %v", i, err)
		}
	}
	if err := scan.addPacket(packet, pageIndex, granule); err != nil {
		t.Fatalf("add audio packet: %v", err)
	}

	got, err := scan.finish(granule, true)
	if err != nil {
		t.Fatalf("finish: %v", err)
	}
	if want := int64(packetDuration); got != want {
		t.Fatalf("finish() = %d, want %d", got, want)
	}
}

func firstOpusAudioPacket(t *testing.T) ([]byte, int) {
	t.Helper()

	file, err := os.Open(filepath.Join("testdata", "sample.opus"))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	t.Cleanup(func() { _ = file.Close() })

	reader := bufio.NewReader(file)
	var (
		packet      []byte
		packetIndex int
	)
	for pageIndex := 0; ; pageIndex++ {
		_, _, _, segments, body, err := readOggPage(reader)
		if err != nil {
			t.Fatalf("read Ogg page: %v", err)
		}

		position := 0
		for _, segment := range segments {
			n := int(segment)
			packet = append(packet, body[position:position+n]...)
			position += n
			if segment == oggSegmentMax {
				continue
			}
			if packetIndex >= 2 {
				return append([]byte(nil), packet...), pageIndex
			}
			packetIndex++
			packet = packet[:0]
		}
	}
}
