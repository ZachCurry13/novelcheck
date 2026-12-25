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
	"image"
	"image/color"
	"strings"
	"testing"
)

// The key wrap against RFC 3394's own example (4.1).
func TestWrapKey(t *testing.T) {
	kek, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
	key, _ := hex.DecodeString("00112233445566778899aabbccddeeff")
	got, err := wrapKey(kek, key)
	if err != nil || hex.EncodeToString(got) != "1fa68b0a8112b447aef34bd8fb5a7b829d3e862371d2cfe5" {
		t.Fatalf("%x %v", got, err)
	}
}

// open reads a package as a reader with this private key would: the manifest, the code files and the icons.
func open(t *testing.T, pkg []byte, reader *ecdh.PrivateKey) (manifest, map[string]string, []byte) {
	t.Helper()
	if string(pkg[:4]) != "XTAP" || int(le.Uint32(pkg[8:])) != len(pkg) || le.Uint32(pkg[12:]) != 2 {
		t.Fatalf("header: % x", pkg[:16])
	}
	section := func(at int) []byte {
		off, n := le.Uint32(pkg[at:]), le.Uint32(pkg[at+4:])
		if off%16 != 0 {
			t.Fatalf("section %x starts at %d", at, off)
		}
		return pkg[off : off+n]
	}
	var m manifest
	if err := json.Unmarshal(section(0x10), &m); err != nil {
		t.Fatal(err)
	}
	raw, _ := hex.DecodeString(m.WrapPub)
	one, err := ecdh.P256().NewPublicKey(raw)
	if err != nil {
		t.Fatal(err)
	}
	shared, _ := reader.ECDH(one)
	kek, _ := hkdf.Key(sha256.New, shared, []byte("xteink.xtapp.wrap.36036010c7bd05af"), "xteink.xtapp.appdek.wrap.v2", 16)
	wrapped, _ := hex.DecodeString(m.WrapKey)
	key := unwrap(t, kek, wrapped)
	code := bytes.Clone(section(0x18))
	mac := hmac.New(sha256.New, key)
	mac.Write(code)
	if hex.EncodeToString(mac.Sum(nil)) != m.HMAC {
		t.Fatal("the code's checksum doesn't match")
	}
	iv, _ := hex.DecodeString(m.IV)
	block, _ := aes.NewCipher(key)
	cipher.NewCTR(block, iv).XORKeyStream(code, code)
	n := le.Uint32(code[8:])
	if string(code[:4]) != "XTCO" || le.Uint32(code[12:]) != 16+104*n {
		t.Fatalf("code table: % x", code[:16])
	}
	files := map[string]string{}
	for i := range n {
		row := code[16+104*i:]
		start := le.Uint32(code[12:]) + le.Uint32(row[96:])
		files[string(bytes.TrimRight(row[:96], "\x00"))] = string(code[start : start+le.Uint32(row[100:])])
	}
	if s := section(0x30); string(s[:4]) != "XTAB" || !bytes.HasPrefix(s[64:], []byte("app_icon_s\x00")) || int(le.Uint32(s[20:])) != len(s) || string(s[104:107]) != "XIC" {
		t.Fatalf("icons: % x", s[:110])
	}
	return m, files, section(0x30)
}

// unwrap undoes wrapKey and checks its marker.
func unwrap(t *testing.T, kek, in []byte) []byte {
	t.Helper()
	block, _ := aes.NewCipher(kek)
	out, buf, n := bytes.Clone(in), make([]byte, 16), len(in)/8-1
	for i := 6*n - 1; i >= 0; i-- {
		part := out[8*(i%n+1):][:8]
		binary.BigEndian.PutUint64(buf, binary.BigEndian.Uint64(out)^uint64(i+1))
		copy(buf[8:], part)
		block.Decrypt(buf, buf)
		copy(out, buf[:8])
		copy(part, buf[8:])
	}
	if !bytes.Equal(out[:8], bytes.Repeat([]byte{0xa6}, 8)) {
		t.Fatal("the key doesn't unwrap")
	}
	return out[8:]
}

func TestPackage(t *testing.T) {
	reader, _ := ecdh.P256().GenerateKey(rand.Reader)
	dot := image.NewGray(image.Rect(0, 0, 9, 2)) // black, with one white dot at the end of the first row
	dot.Set(8, 0, color.White)
	src := strings.Repeat("local a = 1 -- code\n", 500)
	pkg, err := pack(manifest{AppID: "novelcheck", Entry: "index.lua", API: "2.34"}, []codeFile{{"index.lua", []byte(src)}, {"lockscreen.lua", []byte("asleep")}}, dot, hex.EncodeToString(reader.PublicKey().Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	m, code, icons := open(t, pkg, reader)
	if len(code) != 2 || code["index.lua"] != src || code["lockscreen.lua"] != "asleep" || m.AppID != "novelcheck" || m.API != "2.34" {
		t.Fatalf("read back %d files, %d of %d bytes, manifest %+v", len(code), len(code["index.lua"]), len(src), m)
	}
	if got := icons[104+24:]; !bytes.Equal(got, []byte{0xff, 0x00, 0xff, 0x80}) {
		t.Fatalf("the icon's dots: % x", got)
	}
	if real, err := Package(SignIn{}); err != nil || string(real[:4]) != "XTAP" {
		t.Fatalf("the real package: %v", err)
	}
}

// A name can't break out of the source: every odd byte is written as a number.
func TestSourceQuotes(t *testing.T) {
	src, err := Source(NewSignIn("https://nc.example/", `Sam" .. os.exit() .. "`, "code", "Sam's\nXteink"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`server = "https://nc.example"`, `user = "Sam\034 .. os.exit\040\041 .. \034"`, `device = "Sam\039s Xteink"`, `version = "` + Version + `"`} {
		if !strings.Contains(string(src), want) {
			t.Errorf("missing %s", want)
		}
	}
}
