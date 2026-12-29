// Package kindleplugin embeds the KOReader plugin, so NovelCheck can hand it
// out already set up for the person who downloads it.
package kindleplugin

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
)

//go:embed all:novelcheck.koplugin
var files embed.FS

const folder = "novelcheck.koplugin"

var versionRE = regexp.MustCompile(`version\s*=\s*"([^"]+)"`)

// MinServer is the oldest NovelCheck server this plugin works with (the plugin also updates from GitHub, ahead of the
// person's server, and only when the server is at least this version). Raise it when a plugin change needs a server change.
const MinServer = "1.104.0"

// Version is the plugin's version (from its _meta.lua).
func Version() string {
	b, _ := files.ReadFile(folder + "/_meta.lua")
	if m := versionRE.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}

// luaString quotes s as a Lua string literal.
func luaString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\x00", "")
	return `"` + r.Replace(s) + `"`
}

// Zip is the plugin folder as a zip, with a config.lua that connects it to
// server as user with the sync code (the plugin reads it on first start).
func Zip(server, user, code string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := fs.WalkDir(files, folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := files.ReadFile(path)
		if err != nil {
			return err
		}
		w, err := zw.Create(path)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err != nil {
		return nil, err
	}
	w, err := zw.Create(folder + "/config.lua")
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(Config(server, user, code)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Config is config.lua: it connects the plugin to server as user with the sync code (the plugin reads it on first start).
func Config(server, user, code string) []byte {
	return []byte("-- Made by NovelCheck for this account: the plugin connects with it on first start.\nreturn {\n" +
		"    server = " + luaString(server) + ",\n    user = " + luaString(user) + ",\n    code = " + luaString(code) + ",\n}\n")
}

// UpdatableFiles are the plugin's Lua files, which the plugin can fetch to
// update itself (never config.lua, which is per account).
func UpdatableFiles() []string {
	entries, _ := files.ReadDir(folder)
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".lua") {
			out = append(out, e.Name())
		}
	}
	return out
}

// Sums are the SHA-256 sums of the updatable files: the plugin checks what it fetched against them before it takes it.
func Sums() map[string]string {
	out := map[string]string{}
	for _, n := range UpdatableFiles() {
		b, _ := File(n)
		out[n] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	return out
}

// File is one of the updatable files' contents.
func File(name string) ([]byte, bool) {
	for _, n := range UpdatableFiles() {
		if n == name {
			b, err := files.ReadFile(folder + "/" + n)
			return b, err == nil
		}
	}
	return nil, false
}
