/* NovelCheck Kindle app: books from NovelCheck onto this Kindle, into the Kindle's own library or KOReader's folder, saved by
   KindleForge's helper with the Kindle's curl. ES5 only. */
var got = {}, getting = {}; // by a book's id: downloaded on this Kindle since the last sync, and being downloaded now
try { got = JSON.parse(localStorage.getItem("nc-got")) || {}; } catch (e) {}
function onKindle(b) { return got[b.id] || b.on_device; }

// downloadButton gets the book. What it says follows from what is known of the book, so it is right in a list that is drawn again too;
// once the book is on the Kindle it is only words (style.css: a switched-off button has no frame).
function downloadButton(b, main) {
  var btn = el("button", main ? "main wide get" : "main get");
  btn.book = b;
  btn.onclick = function () { download(b); };
  paintDownload(btn);
  return btn;
}
function paintDownload(btn) {
  var b = btn.book, words = onKindle(b) ? "On Kindle" : getting[b.id] ? "Downloading…" : isPending(b.id) ? "Waiting" : "";
  btn.disabled = !!words;
  btn.textContent = words || (/wide/.test(btn.className) ? "Download to this Kindle" : "Download");
}
function paintDownloads() {
  var all = document.querySelectorAll("button.get");
  for (var i = 0; i < all.length; i++) paintDownload(all[i]);
}

// download asks the server for a Kindle copy (it may convert first), then has utild save it into documents/NovelCheck. The server puts a
// book that is downloaded on the Nightstand, so a page of it on the screen is asked for again. then runs when
// it has ended, well or not.
function download(b, then, tries) {
  if (getting[b.id] && !tries) return then && then(); // tapped while a whole list is downloaded
  var end = function (said) {
    delete getting[b.id];
    paintDownloads();
    if (said) note(said);
    if (then) then();
  };
  if (state.offline) { // known to be offline: wait for Wi-Fi instead of failing
    queueDownload(b);
    retryPending();
    return end();
  }
  getting[b.id] = true;
  paintDownloads();
  if (stored("nc-dest") === "koreader") return saveForKOReader(b, end); // the book as it is, in KOReader's folder, like the plugin
  api("GET", "/kosync/plugin/kindle/" + b.id + "?check=1", null, function (err, data, status) {
    if (err) {
      if (status !== 0) return end(err);
      setOffline(true, 0);
      queueDownload(b);
      return end();
    }
    if (status === 202) {
      if (tries > 100) return end("This is taking too long. Try again later.");
      note((data && data.message) || "Getting it ready for Kindle…");
      return setTimeout(function () { download(b, then, (tries || 0) + 1); }, 6000);
    }
    save(b, data.file, end);
  });
}

// thumbnail gives a downloaded book its cover in the Kindle's library. For a book copied onto it, the Kindle often
// shows a plain tile and looks for the picture in system/thumbnails, named after the book's key and type in its
// library database (the way Calibre does it). Once the Kindle has listed the book, the cover from NovelCheck goes
// there. It runs in the background after the download reports back, and only with a real picture (never the drawn
// stand-in).
function thumbnail(b, path) {
  if (!/^[A-Za-z0-9\/._-]+$/.test(path)) return "";
  var snap = "/tmp/nc_th.db", dir = "/mnt/us/system/thumbnails";
  return "; ( for i in 1 2 3 4 5 6; do sleep 5; cp /var/local/cc.db " + snap + "; [ -e /var/local/cc.db-wal ] && cp /var/local/cc.db-wal " + snap + "-wal; " +
    "K=$(sqlite3 " + snap + " \"SELECT p_cdeKey || '_' || p_cdeType FROM Entries WHERE p_location='" + path + "' LIMIT 1\"); rm -f " + snap + "*; " +
    "[ -n \"$K\" ] && break; done; if [ -n \"$K\" ]; then mkdir -p " + dir + "; T=\"" + dir + "/thumbnail_${K}_portrait.jpg\"; " +
    "if curl -sfL -H " + sh("x-auth-user: " + NC.user) + " -H " + sh("x-auth-key: " + NC.key) + " -o \"$T.part\" -w '%{content_type}' " +
    sh(server() + "/kosync/plugin/cover/" + b.id + "?size=l") + " | grep -q jpeg; then mv \"$T.part\" \"$T\"; else rm -f \"$T.part\"; fi; fi ) >/dev/null 2>&1 &";
}

// saveForKOReader downloads the book in its own format (EPUB, no conversion) into the NovelCheck folder inside KOReader's home
// folder (read from KOReader's settings, as the plugin does), where KOReader finds it. The file name comes from the server.
function saveForKOReader(b, end) {
  var out = "/tmp/nc-dl-" + b.id + ".txt", tmp = "/tmp/nc-ko-" + b.id + ".part", hdr = "/tmp/nc-ko-" + b.id + ".hdr";
  var cmd = "rm -f " + out + " " + hdr + "; H=$(sed -n 's/.*\\[\"home_dir\"\\] = \"\\(.*\\)\".*/\\1/p' /mnt/us/koreader/settings.reader.lua 2>/dev/null | head -1); " +
    "[ -d \"$H\" ] || H=/mnt/us/documents; D=\"${H%/}/NovelCheck\"; mkdir -p \"$D\"; " +
    "if curl -sfL -D " + hdr + " -H " + sh("x-auth-user: " + NC.user) + " -H " + sh("x-auth-key: " + NC.key) + " -o " + tmp + " " + sh(server() + "/kosync/plugin/book/" + b.id + "/book") +
    "; then F=$(sed -n 's/^[Cc]ontent-[Dd]isposition:.*filename=\"\\(.*\\)\".*/\\1/p' " + hdr + " | tr -d '\\r' | tr '/' '_'); [ -n \"$F\" ] || F=book-" + b.id + ".epub; mv " + tmp + " \"$D/$F\"; echo ok > " + out +
    "; else rm -f " + tmp + "; echo failed > " + out + "; fi; rm -f " + hdr + "; echo END >> " + out;
  runDownload(b, cmd, out, " for KOReader", b.title + " is in KOReader's NovelCheck folder.", end);
}

function save(b, file, end) {
  var dir = "/mnt/us/documents/NovelCheck", out = "/tmp/nc-dl-" + b.id + ".txt";
  var part = dir + "/" + file + ".part";
  var cmd = "mkdir -p " + dir + "; rm -f " + out + "; if curl -sfL -H " + sh("x-auth-user: " + NC.user) +
    " -H " + sh("x-auth-key: " + NC.key) + " -o " + sh(part) + " " + sh(server() + "/kosync/plugin/kindle/" + b.id) +
    "; then mv " + sh(part) + " " + sh(dir + "/" + file) + "; lipc-set-prop com.lab126.scanner doFullScan 1; echo ok > " + out +
    "; else rm -f " + sh(part) + "; echo failed > " + out + "; fi; echo END >> " + out + thumbnail(b, dir + "/" + file);
  runDownload(b, cmd, out, " as " + file, b.title + " is in your Kindle library.", end);
}

// runDownload has the helper do it and waits for what it wrote in out
function runDownload(b, cmd, out, how, said, end) {
  if (!run(cmd)) return end("Saving books needs KindleForge's helper. Open KindleForge once, then try again.");
  note("Downloading " + b.title + "…");
  waitFor(out, 600, function (text) {
    if (text && text.indexOf("ok") >= 0) {
      got[b.id] = true;
      keep("nc-got", JSON.stringify(got));
      logLine("downloaded " + b.title + how);
      if ((nowScreen().book || {}).id === b.id) details(b.id, true);
      return end(said);
    }
    logLine("download failed: " + b.title + how + ": " + (text == null ? "no answer from the Kindle helper" : text.replace(/\s+/g, " ")));
    sendLog("a download failed");
    end(text == null ? HELPER_HINT : "The download failed. Check Wi-Fi and try again.");
  });
}

// downloadBooks downloads books one after another (the ones already on the Kindle count as done); done(downloaded, total).
function downloadBooks(books, done) {
  var todo = books.slice(), have = 0;
  (function nextBook() {
    var b = todo.shift();
    if (!b) { refresh(); return done(have, books.length); }
    if (onKindle(b)) { have++; return nextBook(); }
    download(b, function () { if (got[b.id]) have++; nextBook(); });
  })();
}
