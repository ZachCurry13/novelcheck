/* NovelCheck Kindle app: screens made of rows to tap: More with its three parts, and what is behind Sort. ES5 only. */

// menuScreen takes {title, tab, rows(): lines (lists.js line), empty}; parts: [name, rows()] each instead of rows, with tabs at the top
function menuScreen(o) {
  o.menu = true;
  o.part = o.parts && o.parts[0];
  o.draw = o.draw || function (m, s) {
    if (s.parts) m.appendChild(partTabs(s));
    var rows = s.part ? s.part[1]() : s.rows();
    if (!rows.length) m.appendChild(el("p", "", s.empty || "Nothing here."));
    drawRows(m, s, rows, function (r) {
      r.side = r.side || (r.tap ? "›" : "");
      r.cls = "menu";
      return line(r);
    });
  };
  return o;
}
function partTabs(s) {
  var bar = el("div", "parts");
  for (var i = 0; i < s.parts.length; i++) (function (p) {
    bar.appendChild(el("button", p === s.part ? "on" : "", p[0])).onclick = function () { s.part = p; s.page = 0; drawScreen(); };
  })(s.parts[i]);
  return bar;
}
function refreshMenu() { if (nowScreen().menu) drawScreen(); }

function ago(ms) {
  var m = Math.round((new Date().getTime() - ms) / 60000);
  return m < 2 ? "just now" : m < 120 ? m + " min ago" : m < 2880 ? Math.round(m / 60) + " h ago" : Math.round(m / 1440) + " days ago";
}

function more() { return menuScreen({ title: "More", tab: "more", parts: [["Device", thisKindle], ["Books", otherBooks], ["Settings", settings]] }); }
function item(title, small, tap) { return { title: title, small: [small], tap: tap }; }

function thisKindle() {
  var mine = cachedList("kindle-mine"), out = [
    item("On this Kindle", mine ? count(mine.books.length, "book") : "Your books here, with their spice level", function () { openList(onThisKindle()); }),
    item("Back up now", backupText(), function () { runTool("NC_BACKUP"); }),
    item("Restore books", "From NovelCheck's backup of this Kindle", function () { runTool("NC_RESTORE"); }),
    item("Delete crash logs", "Error reports the Kindle's own software leaves", function () { runTool("NC_CRASH"); })];
  if (newest) out.unshift(item("Update NovelCheck", "Version " + newest.version + " is ready", function () { update(newest); }));
  return out;
}

function otherBooks() {
  return [
    item("Discover", "Picked for you from the library", function () { openList(discover()); }),
    item("Collections", "Books that belong together", function () { openList(collections()); }),
    item("Want to read", "Your Hardcover shelf", showWant),
    item("Free books", "Classics, free to add", function () { showFree(""); }),
    item("Books I hid", "Show them again", showHidden)];
}

function settings() {
  return [
    item("Downloads go to " + (stored("nc-dest") === "koreader" ? "KOReader" : "the Kindle library"), "Tap to change", function () { runTool("NC_DEST"); }),
    item("Install the KOReader plugin", "NovelCheck inside KOReader, signed in as you", function () { runTool("NC_PLUGIN"); }),
    item("Something not working?", "Send a check of this Kindle to NovelCheck", sendCheck),
    item("Version " + (NC.version || "?"), updateText, function () { updateText = "Looking for a new version…"; drawScreen(); checkUpdate(); }),
    item("Signed in as " + (NC.user || "?"), String(NC.device || "").replace(/ \(Amazon reader\)$/, ""))];
}

// sortScreen is behind Sort on a list: getting all its books, the order, and which books show
function sortScreen(list) {
  return menuScreen({ title: "Sort and show", rows: function () {
    var out = [], books = shown(list), missing = [], i;
    for (i = 0; i < books.length; i++) if (books[i].url && !onKindle(books[i])) missing.push(books[i]);
    if (missing.length) out.push({ title: "Download all " + missing.length + " that are not here", small: ["They download one after another"], tap: function () {
      goBack();
      downloadBooks(missing, function (n, total) {
        logLine("download all: " + n + " of " + total);
        note("Downloaded " + n + " of " + count(total, "book") + ".");
      });
    } });
    var pick = function (title, small, on, fn) { out.push({ title: title, small: [small], side: tick(on), tap: function () { fn(); drawScreen(); } }); };
    for (i = 0; i < SORTS.length; i++) (function (k) { pick(k[1], "", sortKey === k[0], function () { sortKey = k[0]; keep("nc-sort", sortKey); }); })(SORTS[i]);
    for (i = 0; i < SHOWS.length; i++) (function (k) { pick(k[1], "", state.show === k[0], function () { state.show = k[0]; keep("nc-show", state.show); }); })(SHOWS[i]);
    for (i = 0; i < SPICE_NAMES.length; i++) (function (n) {
      pick("Only spice level " + n, SPICE_NAMES[n] + " (tick as many levels as you like)", !!state.levels[n], function () { state.levels[n] = !state.levels[n]; });
    })(i);
    return out;
  } });
}
function tick(on) {
  var t = el("span", on ? "tick on" : "tick");
  t.appendChild(el("i"));
  return t;
}
