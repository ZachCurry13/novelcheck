package kindleplugin

import (
	"os/exec"
	"testing"
)

// The plugin asks for stars where a story ends, although a sample of another book follows, and offers the next one of the series.
func TestFinishAndSeries(t *testing.T) { runLua(t, "finish.lua") }

// A backup asks only about what is new or changed since the last one.
func TestBackupNote(t *testing.T) { runLua(t, "backup.lua") }

func runLua(t *testing.T, script string) {
	for _, lua := range []string{"luajit", "lua5.1", "lua5.4", "lua5.5", "lua"} {
		if _, err := exec.LookPath(lua); err == nil {
			if out, err := exec.Command(lua, "testdata/"+script, "novelcheck.koplugin", "../xteink-app/testdata/json.lua").CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", lua, err, out)
			}
			return
		}
	}
	t.Skip("needs Lua")
}
