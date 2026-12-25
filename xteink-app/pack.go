package xteinkapp

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
)

// The .xtapp container of the Xteink's own firmware ("Licorice"), as the open-source packers describe it
// (github.com/omlet05/shelfmark-xteink, github.com/kycube/x4pro-emu, both MIT; written anew here): a header, the manifest,
// the encrypted Lua source, and an icon. The code is encrypted with a key of its own, which is wrapped for the reader's
// public key; every reader has the same one, so one file installs on any of them.
const (
	keyWrapID = "36036010c7bd05af"
	readerKey = "04085a8cf979b14b0792abdb3fd97c6a347ff6cd968e33475b73d6daa4fceee7ef245b28a54ba0e310f04f227d380be89a38f54bf5516bcb518614291a569799ff"

	headerSize  = 0x80
	maxManifest = 8192
	maxCode     = 512 << 10 // more is streamed from the card, which this packer doesn't do
)

type manifest struct {
	AppID       string   `json:"app_id"`
	Name        string   `json:"display_name"`
	Version     string   `json:"version"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Entry       string   `json:"entry"`
	API         string   `json:"api"`
	Permissions []string `json:"permissions"`
	Home        bool     `json:"home"`
	Requires    []string `json:"requires"`

	Sleep   json.RawMessage `json:"lockscreen,omitempty"`     // the sleep screen's file, and how often it runs
	Actions json.RawMessage `json:"reader_actions,omitempty"` // the app's button in the reader's own book page

	WrapAlg   string `json:"dek_wrap_alg"`
	WrapKeyID string `json:"dek_wrap_key_id"`
	WrapPub   string `json:"dek_wrap_ephemeral_pub"`
	WrapKey   string `json:"wrapped_dek_pack"`
	IV        string `json:"iv_code"`
	HMAC      string `json:"hmac_code"`
}

var le = binary.LittleEndian

// codeFile is one Lua file of the package.
type codeFile struct {
	name string
	code []byte
}

// pack builds the container for the reader whose public key (hex, uncompressed P-256) is pub.
func pack(m manifest, code []codeFile, icon image.Image, pub string) ([]byte, error) {
	random := make([]byte, 32) // the code's key, then the counter's start
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	key, iv := random[:16], random[16:]
	ephemeral, wrapped, err := wrapFor(pub, key)
	if err != nil {
		return nil, err
	}
	body := codeTable(code)
	if len(body) > maxCode {
		return nil, errors.New("the app's code is too large for one package")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	cipher.NewCTR(block, iv).XORKeyStream(body, body)
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	m.WrapAlg, m.WrapKeyID = "P256-ECDH-HKDF-SHA256-AESKW", keyWrapID
	m.WrapPub, m.WrapKey = hex.EncodeToString(ephemeral), hex.EncodeToString(wrapped)
	m.IV, m.HMAC = hex.EncodeToString(iv), hex.EncodeToString(mac.Sum(nil))
	man, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if len(man) > maxManifest {
		return nil, errors.New("the app's manifest is too large")
	}

	out := make([]byte, headerSize)
	section := func(at int, data []byte) { // each section's place and length go into the header
		out = append(out, make([]byte, -len(out)&15)...)
		le.PutUint32(out[at:], uint32(len(out)))
		le.PutUint32(out[at+4:], uint32(len(data)))
		out = append(out, data...)
	}
	section(0x10, man)
	section(0x18, body)
	section(0x30, iconTable(icon))
	copy(out, "XTAP")
	le.PutUint16(out[4:], 1)
	le.PutUint16(out[6:], headerSize)
	le.PutUint32(out[8:], uint32(len(out)))
	le.PutUint32(out[12:], 2) // what is encrypted: the code
	return out, nil
}

// codeTable is the code section before encryption: a row for each file (its name, where it starts after the table, its length),
// then the files.
func codeTable(files []codeFile) []byte {
	const head, entry = 16, 104
	end := head + entry*len(files)
	b := make([]byte, end)
	copy(b, "XTCO")
	le.PutUint16(b[4:], 1)
	le.PutUint32(b[8:], uint32(len(files)))
	le.PutUint32(b[12:], uint32(end))
	for i, f := range files {
		row := b[head+entry*i:]
		copy(row[:95], f.name)
		le.PutUint32(row[96:], uint32(len(b)-end))
		le.PutUint32(row[100:], uint32(len(f.code)))
		b = append(b, f.code...)
	}
	return b
}

// iconTable is the icons section: one picture, one bit per dot, a set bit is black.
func iconTable(img image.Image) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	row := (w + 7) / 8
	pic := make([]byte, 24+row*h)
	copy(pic, "XIC\x00")
	le.PutUint16(pic[4:], uint16(w))
	le.PutUint16(pic[6:], uint16(h))
	pic[8], pic[9], pic[10] = 1, 1, 1
	le.PutUint32(pic[16:], uint32(row*h))
	for y := range h {
		for x := range w {
			if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
				pic[24+y*row+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	const head, entry = 64, 40
	b := make([]byte, head+entry)
	copy(b, "XTAB")
	le.PutUint16(b[4:], 1)
	le.PutUint32(b[8:], 1)
	le.PutUint32(b[12:], head)
	le.PutUint32(b[16:], head+entry)
	le.PutUint32(b[20:], uint32(head+entry+len(pic)))
	copy(b[head:], "app_icon_s")
	le.PutUint32(b[head+28:], uint32(len(pic)))
	le.PutUint16(b[head+32:], uint16(w))
	le.PutUint16(b[head+34:], uint16(h))
	b[head+36] = 1
	return append(b, pic...)
}

// wrapFor encrypts key so that only the holder of pub's private key can read it, and returns the one-time public key with it.
func wrapFor(pub string, key []byte) (ephemeral, wrapped []byte, err error) {
	raw, err := hex.DecodeString(pub)
	if err != nil {
		return nil, nil, err
	}
	to, err := ecdh.P256().NewPublicKey(raw)
	if err != nil {
		return nil, nil, err
	}
	one, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	shared, err := one.ECDH(to)
	if err != nil {
		return nil, nil, err
	}
	kek, err := hkdf.Key(sha256.New, shared, []byte("xteink.xtapp.wrap."+keyWrapID), "xteink.xtapp.appdek.wrap.v2", 16)
	if err != nil {
		return nil, nil, err
	}
	wrapped, err = wrapKey(kek, key)
	return one.PublicKey().Bytes(), wrapped, err
}

// wrapKey is the AES key wrap of RFC 3394.
func wrapKey(kek, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	out := append(bytes.Repeat([]byte{0xa6}, 8), key...)
	buf, n := make([]byte, 16), len(key)/8
	for t := range 6 * n {
		part := out[8*(t%n+1):][:8]
		copy(buf, out[:8])
		copy(buf[8:], part)
		block.Encrypt(buf, buf)
		binary.BigEndian.PutUint64(out, binary.BigEndian.Uint64(buf)^uint64(t+1))
		copy(part, buf[8:])
	}
	return out, nil
}
