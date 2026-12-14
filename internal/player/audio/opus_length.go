package audio

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/tphakala/go-opus/opus"
)

const (
	oggHeaderLen   = 27
	oggFlagEOS     = 0x04
	oggGranuleNone = int64(-1)
	oggSegmentMax  = 255
)

type opusLengthScan struct {
	packetIndex    int
	firstAudioPage int
	firstGranule   int64
	firstSamples   int64
	totalSamples   int64
}

func (s *opusLengthScan) addPacket(packet []byte, pageIndex int, pageGranule int64) error {
	if s.packetIndex >= 2 {
		samples, err := opus.PacketDuration(packet)
		if err != nil {
			return fmt.Errorf("duración de paquete Opus: %w", err)
		}
		if s.firstAudioPage < 0 {
			s.firstAudioPage = pageIndex
			s.firstGranule = pageGranule
		}
		if pageIndex == s.firstAudioPage {
			s.firstSamples += int64(samples)
		}
		s.totalSamples += int64(samples)
	}
	s.packetIndex++
	return nil
}

func (s *opusLengthScan) finish(finalGranule int64, eos bool) (int64, error) {
	if s.firstAudioPage < 0 {
		return 0, errors.New("archivo Opus sin paquetes de audio")
	}
	if finalGranule < 0 {
		return 0, errors.New("archivo Opus sin posición de granule")
	}
	if s.firstGranule <= s.firstSamples {
		return 0, fmt.Errorf(
			"posición de granule inicial no soportada: %d para %d muestras",
			s.firstGranule, s.firstSamples,
		)
	}
	offset := s.firstGranule - s.firstSamples
	if eos {
		return finalGranule - offset, nil
	}
	return s.totalSamples, nil
}

// opusSequentialLength returns the samples per channel that sequential decoding
// yields for an Ogg Opus stream whose granule positions do not start at zero.
func opusSequentialLength(file *os.File, preSkip int) (int64, error) {
	cur, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, err
	}
	decoded, err := scanOpusLength(file)
	if _, seekErr := file.Seek(cur, io.SeekStart); seekErr != nil && err == nil {
		return 0, seekErr
	}
	if err != nil {
		return 0, err
	}
	decoded -= int64(preSkip)
	if decoded <= 0 {
		return 0, fmt.Errorf("longitud de Opus inválida: %d muestras", decoded)
	}
	return decoded, nil
}

// scanOpusLength measures the first logical stream by reading its Ogg pages. It
// returns the decoded samples per channel before the pre-skip. It expects the
// positive initial granule offset that makes oggopus reject Length, and returns
// an error for any other layout so a wrong length is never reported.
func scanOpusLength(file *os.File) (int64, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	br := bufio.NewReader(file)

	var (
		serial       uint32
		serialSet    bool
		pageIndex    int
		partial      []byte
		lengthScan   = opusLengthScan{firstAudioPage: -1}
		finalGranule = int64(-1)
		eos          bool
	)

	for {
		granule, pageSerial, flags, segments, body, err := readOggPage(br)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
		if !serialSet {
			serial, serialSet = pageSerial, true
		}
		if pageSerial != serial {
			break
		}
		eos = flags&oggFlagEOS != 0
		if granule != oggGranuleNone {
			finalGranule = granule
		}

		pos := 0
		for _, seg := range segments {
			n := int(seg)
			partial = append(partial, body[pos:pos+n]...)
			pos += n
			if seg == oggSegmentMax {
				continue
			}
			if err := lengthScan.addPacket(partial, pageIndex, granule); err != nil {
				return 0, err
			}
			partial = partial[:0]
		}
		pageIndex++
	}

	if !serialSet {
		return 0, errors.New("archivo Opus sin páginas Ogg")
	}
	return lengthScan.finish(finalGranule, eos)
}

// readOggPage reads one page, verifying its CRC. A clean end at a page boundary
// returns io.EOF; a page cut mid-structure returns an error wrapping
// io.ErrUnexpectedEOF.
func readOggPage(br *bufio.Reader) (granule int64, serial uint32, flags byte, segments, body []byte, err error) {
	var hdr [oggHeaderLen]byte
	if _, err = io.ReadFull(br, hdr[:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return 0, 0, 0, nil, nil, truncatedPage(err)
		}
		return 0, 0, 0, nil, nil, err
	}
	if string(hdr[0:4]) != "OggS" {
		return 0, 0, 0, nil, nil, errors.New("cabecera de página Ogg inválida")
	}
	if hdr[4] != 0 {
		return 0, 0, 0, nil, nil, fmt.Errorf("versión de página Ogg no soportada: %d", hdr[4])
	}
	granule = int64(binary.LittleEndian.Uint64(hdr[6:14]))
	serial = binary.LittleEndian.Uint32(hdr[14:18])
	flags = hdr[5]

	nseg := int(hdr[26])
	if nseg == 0 {
		return 0, 0, 0, nil, nil, errors.New("página Ogg con tabla de segmentos vacía")
	}
	segments = make([]byte, nseg)
	if _, err = io.ReadFull(br, segments); err != nil {
		return 0, 0, 0, nil, nil, truncatedPage(err)
	}
	bodyLen := 0
	for _, s := range segments {
		bodyLen += int(s)
	}
	body = make([]byte, bodyLen)
	if _, err = io.ReadFull(br, body); err != nil {
		return 0, 0, 0, nil, nil, truncatedPage(err)
	}

	stored := binary.LittleEndian.Uint32(hdr[22:26])
	for i := 22; i < 26; i++ {
		hdr[i] = 0
	}
	sum := oggCRCUpdate(0, hdr[:])
	sum = oggCRCUpdate(sum, segments)
	sum = oggCRCUpdate(sum, body)
	if sum != stored {
		return 0, 0, 0, nil, nil, fmt.Errorf(
			"CRC de página Ogg inválido (guardado %#08x, calculado %#08x)", stored, sum,
		)
	}
	return granule, serial, flags, segments, body, nil
}

func truncatedPage(err error) error {
	if errors.Is(err, io.EOF) {
		err = io.ErrUnexpectedEOF
	}
	return fmt.Errorf("página Ogg truncada: %w", err)
}

var oggCRCTable = func() (table [256]uint32) {
	for i := range table {
		crc := uint32(i) << 24
		for bit := 0; bit < 8; bit++ {
			if crc&0x80000000 != 0 {
				crc = crc<<1 ^ 0x04c11db7
			} else {
				crc <<= 1
			}
		}
		table[i] = crc
	}
	return table
}()

func oggCRCUpdate(crc uint32, p []byte) uint32 {
	for _, b := range p {
		crc = crc<<8 ^ oggCRCTable[byte(crc>>24)^b]
	}
	return crc
}

func oggCRC(p []byte) uint32 {
	return oggCRCUpdate(0, p)
}
