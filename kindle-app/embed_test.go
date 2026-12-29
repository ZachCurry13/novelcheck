package kindleapp

import (
	"crypto/sha256"
	"encoding/hex"
	"os/exec"
	"testing"
)

// appHash is the app's files for this Version. A change to app/ without a new Version would never reach a Kindle
// (the app only updates to a newer version), so this fails until Version is raised and the hash written here.
const appHash = "449372ce403cf55eb721a12292713808e7742c18e178bc471a1db98986f71618"

func TestVersionRaisedWithTheFiles(t *testing.T) {
	h := sha256.New()
	for _, n := range Files() {
		b, ok := File(n)
		if !ok {
			t.Fatalf("%s can't be read", n)
		}
		h.Write([]byte(n))
		h.Write(b)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != appHash {
		t.Fatalf("the Kindle app's files changed: raise Version (now %s) and set appHash to %s", Version, got)
	}
	if _, ok := File("config.js"); ok {
		t.Fatal("config.js is per account and never served")
	}
}

// The app's own scripts, run where there is a node: the first screen's words, its lists, and nothing newer than ES5 in them.
func TestScripts(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node on this computer")
	}
	if out, err := exec.Command(node, "testdata/app.js", "app").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
