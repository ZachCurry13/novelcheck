package xteinkapp

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// appHash is the app's code for this Version. A reader is only offered a higher version, so a change without a new Version
// would never reach it: this fails until Version is raised and the hash written here.
const appHash = "14500fc05fdf8c6c50d144d7754c8d0f819e8fafd4f381c94270e2c6975fac6b"

func TestVersionRaisedWithTheFiles(t *testing.T) {
	src, err := Source(SignIn{})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(src)
	if got := hex.EncodeToString(sum[:]); got != appHash {
		t.Fatalf("the Xteink app's files changed: raise Version (now %s) and set appHash to %s", Version, got)
	}
}
