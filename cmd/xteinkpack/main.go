// Command xteinkpack writes a general copy of the Xteink app: no sign-in inside, the reader asks for it. NovelCheck's own
// download (Kindle, Setup) is the easier way: that copy is already signed in.
//
//	go run ./cmd/xteinkpack [folder]
package main

import (
	"fmt"
	"os"
	"path/filepath"

	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	out := filepath.Join(dir, xteinkapp.FileName())
	data, err := xteinkapp.Package(xteinkapp.SignIn{})
	if err == nil {
		err = os.WriteFile(out, data, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out, len(data), "bytes")
}
