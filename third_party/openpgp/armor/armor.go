// Package armor keeps the only part of openpgp that the Cosmos SDK imports: the text envelope of
// `keys export` and `keys import`. The work is done by the maintained fork. No OpenPGP cryptography is
// linked: the SDK encrypts with argon2id and ChaCha20-Poly1305. Any other use of openpgp fails to compile.
package armor

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp/armor"
)

// Block is an armored block.
type Block = armor.Block

// MaxInput is far above any exported key (under 1 KiB).
const MaxInput = 64 << 10

// Encode writes an armored block. The checksum keeps files readable by older binaries.
func Encode(out io.Writer, blockType string, headers map[string]string) (io.WriteCloser, error) {
	return armor.EncodeWithChecksumOption(out, blockType, headers, true)
}

var errCorrupt = errors.New("armored key is truncated or corrupted")

// Decode reads one armored block. The fork ignores a missing end line and the checksum; here both are
// required, as in the original package, so that a damaged file is refused instead of misread.
func Decode(in io.Reader) (*Block, error) {
	raw, err := io.ReadAll(io.LimitReader(in, MaxInput+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxInput {
		return nil, errors.New("armored key too large")
	}
	b, err := armor.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(b.Body)
	if err != nil {
		return nil, err
	}
	head, _, ok := strings.Cut(string(raw), "\n-----END "+b.Type+"-----")
	if !ok {
		return nil, errCorrupt
	}
	sum := strings.TrimSpace(head[strings.LastIndexByte(head, '\n')+1:])
	want := crc24(body)
	if sum != "="+base64.StdEncoding.EncodeToString([]byte{byte(want >> 16), byte(want >> 8), byte(want)}) {
		return nil, errCorrupt
	}
	b.Body = bytes.NewReader(body)
	return b, nil
}

// crc24 is the checksum of RFC 4880, section 6.1.
func crc24(data []byte) uint32 {
	crc := uint32(0xb704ce)
	for _, d := range data {
		crc ^= uint32(d) << 16
		for range 8 {
			if crc <<= 1; crc&0x1000000 != 0 {
				crc ^= 0x1864cfb
			}
		}
	}
	return crc & 0xffffff
}
