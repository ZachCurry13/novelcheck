package kindleplugin

import (
	"os/exec"
	"testing"
)

// The plugin asks for stars where a story ends, although a sample of another book follows, and offers the next one of the series.
func TestFinishAndSeries(t *testing.T) {
	for _, lua := range []string{"luajit", "lua5.1", "lua5.4", "lua5.5", "lua"} {
		if _, err := exec.LookPath(lua); err == nil {
			if out, err := exec.Command(lua, "testdata/finish.lua", "novelcheck.koplugin", "../xteink-app/testdata/json.lua").CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", lua, err, out)
			}
			return
		}
	}
	t.Skip("needs Lua")
}
