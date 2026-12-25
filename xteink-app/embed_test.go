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
const appHash = "c70f3836fde816c5382cf0ccaeadaf574e5551951fa31ba31a990e70ea17fe97"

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
