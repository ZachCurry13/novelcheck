// Package xteinkapp holds the NovelCheck app for an Xteink e-reader (an "Ink App" for its own firmware, so nothing on the
// reader is replaced) and builds the one file that installs it, already signed in for the person who downloads it.
package xteinkapp

import (
	"bytes"
	"crypto/md5"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"path"
	"slices"
	"sort"
	"strings"
)

//go:embed app manifest.json icon.png
var files embed.FS

// Version is the app's version. Raise it whenever a file in app/ changes: the app compares it with its own and offers to
// update.
const Version = "1.1.0"

// sleepFile is what the manifest calls the sleep screen.
const sleepFile = "lockscreen.lua"

// SignIn is what a ready-made app file knows about its person. Key is the MD5 of the sync code, as the Kindle app keeps it.
type SignIn struct{ Server, User, Key, Device string }

// NewSignIn makes the sign-in for a person's sync code; name is what the reader is called in NovelCheck.
func NewSignIn(server, user, code, name string) SignIn {
	sum := md5.Sum([]byte(code))
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == '/' || r == '\\' || r == '"' {
			return ' '
		}
		return r
	}, name))
	if r := []rune(name); len(r) > 40 {
		name = string(r[:40])
	}
	return SignIn{strings.TrimRight(server, "/"), user, hex.EncodeToString(sum[:]), name}
}

// FileName is what the app file is called.
func FileName() string { return "NovelCheck-" + Version + ".xtapp" }

// Package is the app as the file the reader installs. An empty SignIn gives a general copy, which asks for the sign-in.
func Package(in SignIn) ([]byte, error) {
	raw, err := files.ReadFile("manifest.json")
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	m.Version = Version
	code, err := Source(in)
	if err != nil {
		return nil, err
	}
	sleep, err := SleepSource(in)
	if err != nil {
		return nil, err
	}
	pic, err := files.ReadFile("icon.png")
	if err != nil {
		return nil, err
	}
	icon, err := png.Decode(bytes.NewReader(pic))
	if err != nil {
		return nil, err
	}
	return pack(m, []codeFile{{m.Entry, code}, {sleepFile, sleep}}, icon, readerKey)
}

// SleepSource is the sleep screen (app/lock.lua) with the few modules it needs. The reader runs it without the app around it.
func SleepSource(in SignIn) ([]byte, error) {
	return join(in, "lock", "app", "conf", "reader", "report", "ui")
}

// Source is the whole app as one Lua file.
func Source(in SignIn) ([]byte, error) {
	entries, err := files.ReadDir("app")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ".lua"); ok && n != "main" && n != "lock" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return join(in, "main", names...)
}

// join makes one file of main and its modules: some firmware versions can't load a second file from a package, so every module
// becomes a function in front of main, loaded with require as if it were a file.
func join(in SignIn, main string, names ...string) ([]byte, error) {
	const load = "local __mods, __loaded = {}, {}\nlocal function require(n)\n  if __loaded[n] == nil then __loaded[n] = __mods[n]() or true end\n  return __loaded[n]\nend\n"
	var b bytes.Buffer
	at := strings.Count(load, "\n") + 3 // the package line and the first module's own opening line come before its text
	var lines strings.Builder           // where each file starts, so an error can name the file it is in
	for _, n := range names {
		src, err := files.ReadFile(path.Join("app", n+".lua"))
		if err != nil {
			return nil, err
		}
		src = bytes.TrimRight(src, "\n")
		fmt.Fprintf(&b, "__mods['%s'] = function()\n%s\nend\n", n, src)
		fmt.Fprintf(&lines, "{ %d, '%s' }, ", at, n)
		at += bytes.Count(src, []byte("\n")) + 3
	}
	last, err := files.ReadFile(path.Join("app", main+".lua"))
	if err != nil {
		return nil, err
	}
	pkg := fmt.Sprintf("__mods['package'] = function() return { version = %s, server = %s, user = %s, key = %s, device = %s, lines = { %s{ %d, '%s' } } } end\n",
		quote(Version), quote(in.Server), quote(in.User), quote(in.Key), quote(in.Device), lines.String(), at-1, main)
	return slices.Concat([]byte(load), []byte(pkg), b.Bytes(), last), nil
}

// quote writes s as a Lua string: every byte outside plain letters, digits and a few signs as \ddd, so no name can end it.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := range len(s) {
		if c := s[i]; c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || strings.IndexByte(" .:/_-", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "\\%03d", c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
