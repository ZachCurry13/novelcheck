# The NovelCheck app for Xteink readers

An "Ink App" for the reader's own firmware. NovelCheck builds it as one `.xtapp` file per person, with the sign-in inside (`Package` in `embed.go`), so keep such a file private. `go run ./cmd/xteinkpack <folder>` writes a general copy that asks for the address, name and password once.

- `app/` is the app, in Lua. `embed.go` joins the files into one, because some firmware versions can't load a second file from a package.
- `pack.go` writes the package. The format, and what an app may call, come from open-source projects: the maker's own documents are by invitation only. Nothing here is copied from the maker.
- **Raise `Version` in `embed.go` whenever a file here changes**, and set `appHash` in `embed_test.go`. A reader is only offered a higher version.

## What to know about the firmware

- An app runs only while it is open. It gets about 1 MB of memory, 32-bit whole numbers, one request at a time, and is closed when it keeps the reader waiting for more than about a second and a half.
- Only GET and POST are used: one firmware never answered a PUT.
- An app can't install a package. A sync fetches a new version (`update.lua`), and a button hands it to the reader if `can_open` says that the firmware opens an app file for an app. If not, or if that didn't lead to the installer, it shows the steps by hand: All Files, the folder, the file, OK.
- The firmware tells an app how far a book is in whole percent and which day it was last read. The exact page, highlights and bookmarks only travel with the reader's own sync (`internal/api/readersync.go`).

## Problems

`trouble.lua` keeps what went wrong and sends it with the next sync: the error, what the app was doing, its last steps, the app and firmware version. `check.lua` tests the reader once for every app and firmware version, and when someone asks for it. Both arrive as e-reader reports in NovelCheck (`/plugin/debug`), and what the reader's own sync asks for is noted by `internal/api/synctrace.go`. An access key that may read the server's errors gets all of it with `GET /api/admin/diagnostics?logs=1`.

## Tests

`go test ./xteink-app` checks the package. `go test ./internal/api -run Xteink` uses the app like a person would, against a real NovelCheck test server: `testdata/reader.lua` stands in for the reader, and the other scripts there tap through the screens. It needs Linux with Lua 5.5 (it also takes 5.4, not tried) and is skipped without it, so also on GitHub. Set `XTEINK_PICS` to a folder to get a picture (SVG) of each screen. The stand-in only does what is publicly known about the firmware, so a pass doesn't prove that a real reader takes it.
