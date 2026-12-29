#!/bin/sh
# NovelCheck app: copies new books from this Kindle to NovelCheck by itself, every 6 hours while the Kindle is on and
# online, with no screen open. The app starts it ("start") each time it is opened; it ends at a restart of the Kindle
# (open the app once afterwards) or when the file bg-off exists in the app's folder. It only sends books NovelCheck
# does not have yet (nor the library), the same ones the app's own backup would. Changes nothing on the Kindle. Log: bg-log.txt.

APP=${NC_APP:-/mnt/us/extensions/novelcheck-app}
ROOT=${NC_ROOT:-/mnt/us/documents}
PIDFILE=${NC_PID:-/tmp/nc-bg.pid}
LOG=$APP/bg-log.txt
EVERY=${NC_EVERY:-21600}
MAX=99614720 # 95 MB: the tunnel refuses bigger bodies

SERVER=$(sed -n 's/.*"server":"\([^"]*\)".*/\1/p' "$APP/config.js")
NCUSER=$(sed -n 's/.*"user":"\([^"]*\)".*/\1/p' "$APP/config.js")
NCKEY=$(sed -n 's/.*"key":"\([^"]*\)".*/\1/p' "$APP/config.js")
DEVICE=$(sed -n 's/.*"device":"\([^"]*\)".*/\1/p' "$APP/config.js")
DEVICE="${DEVICE% (Amazon reader)} (Amazon reader)" # the name the app itself goes by (app.js), so that both fill one backup
VERSION=$(sed -n 's/.*"version":"\([^"]*\)".*/\1/p' "$APP/config.js")
[ -n "$SERVER" ] && [ -n "$NCUSER" ] && [ -n "$NCKEY" ] || exit 1
H1="x-auth-user: $NCUSER"
H2="x-auth-key: $NCKEY"

log() { echo "$(date -u '+%Y-%m-%d %H:%M:%S') $*" >> "$LOG"; if [ "$(wc -c < "$LOG")" -gt 20000 ]; then tail -c 10000 "$LOG" > "$LOG.new" && mv "$LOG.new" "$LOG"; fi; }
size() { stat -c %s "$1" 2>/dev/null || wc -c < "$1"; } # stat, as wc reads the whole book
enc() { sed -e 's/%/%25/g' -e 's/ /%20/g' -e 's/&/%26/g' -e 's/#/%23/g' -e 's/+/%2B/g' -e 's/?/%3F/g'; }

pass() {
    LIST=/tmp/nc-bg-list.txt
    # Amazon's dictionaries and books named by Amazon's code (bought books) are not sent; names with a quote or backslash can't go in the JSON
    find "$ROOT" -type f 2>/dev/null | grep -v -i '/dictionaries/' | grep -v '["\\]' | grep -v -E '(^|[/_ -])B[0-9A-Z]{9}([_. -]|$)|_EBOK|_PDOC|_SAMPLE' > "$LIST"
    JSON=$(while IFS= read -r f; do printf '{"path":"%s","size":%s},' "$f" "$(size "$f")"; done < "$LIST")
    ANSWER=$(curl -sf -m 120 -X POST "$SERVER/kosync/plugin/kindle/check" -H "$H1" -H "$H2" -H "Content-Type: application/json" \
        --data "{\"device\":\"$DEVICE\",\"files\":[${JSON%,}]}") || { log "NovelCheck not reachable"; return; }
    SEND=$(printf '%s' "$ANSWER" | sed -n 's/.*"send":\[\([^]]*\)\].*/\1/p' | sed 's/","/\n/g; s/^"//; s/"$//')
    echo "$SEND" | while IFS= read -r f; do
        [ -n "$f" ] && [ -f "$f" ] || continue
        [ "$(size "$f")" -le "$MAX" ] || continue
        if curl -sf -m 900 -T "$f" -H "$H1" -H "$H2" "$SERVER/kosync/plugin/kindle/file?device=$(printf '%s' "$DEVICE" | enc)&path=$(printf '%s' "$f" | enc)" > /dev/null; then
            log "sent $(basename "$f")"
        else
            log "could not send $(basename "$f")"
        fi
    done
    log "pass done"
}

case "$1" in
start) # from the app: one copy only, of the version installed now (an update leaves the older one running)
    read -r PID RUNS 2>/dev/null < "$PIDFILE"
    if grep -q nc-bg.sh "/proc/$PID/cmdline" 2>/dev/null; then
        [ "$RUNS" = "$VERSION" ] && exit 0
        kill "$PID"
    fi
    nohup sh "$0" loop > /dev/null 2>&1 &
    ;;
once) pass ;;
loop)
    echo "$$ $VERSION" > "$PIDFILE"
    sleep "${NC_FIRST:-900}"
    while [ ! -e "$APP/bg-off" ]; do
        pass
        sleep "$EVERY"
    done
    rm -f "$PIDFILE"
    ;;
esac
