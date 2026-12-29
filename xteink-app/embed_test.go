package xteinkapp

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"testing"
)

// appHash is the app's code for this Version. A reader is only offered a higher version, so a change without a new Version
// would never reach it: this fails until Version is raised and the hash written here.
const appHash = "49a12c293a94e30bdc73e5422a524499dee1752ad87bfaa63e46d45fc1459a97"

func TestVersionRaisedWithTheFiles(t *testing.T) {
	src, err := Source(SignIn{})
	sleep, err2 := SleepSource(SignIn{})
	manifest, err3 := files.ReadFile("manifest.json")
	if err := errors.Join(err, err2, err3); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(slices.Concat(src, sleep, manifest))
	if got := hex.EncodeToString(sum[:]); got != appHash {
		t.Fatalf("the Xteink app's files changed: raise Version (now %s) and set appHash to %s", Version, got)
	}
}
