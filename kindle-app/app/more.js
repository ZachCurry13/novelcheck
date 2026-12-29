/* NovelCheck Kindle app: screens made of rows to tap: the More tab, the settings, and what is behind Sort. ES5 only. */

// menuScreen takes {title, tab, rows(): lines (lists.js line), empty}
function menuScreen(o) {
  o.menu = true;
  o.draw = o.draw || function (m, s) {
    var rows = s.rows();
    if (!rows.length) m.appendChild(el("p", "", s.empty || "Nothing here."));
    drawRows(m, s, rows, function (r) {
      r.side = r.side || (r.tap ? "›" : "");
      r.cls = "menu";
      return line(r);
    });
  };
  return o;
}
function refreshMenu() { if (nowScreen().menu) drawScreen(); }

function ago(ms) {
  var m = Math.round((new Date().getTime() - ms) / 60000);
  return m < 2 ? "just now" : m < 120 ? m + " min ago" : m < 2880 ? Math.round(m / 60) + " h ago" : Math.round(m / 1440) + " days ago";
}

function more() {
  return menuScreen({ title: "More", tab: "more", rows: function () {
    var mine = cachedList("kindle-mine"), out = [];
    var add = function (title, small, tap) { out.push({ title: title, small: [small], tap: tap }); };
    if (newest) add("Update NovelCheck", "Version " + newest.version + " is ready", function () { update(newest); });
    add("On this Kindle", mine ? count(mine.books.length, "book") : "Your books here, with their spice level", function () { openList(onThisKindle()); });
    add("Discover", "Picked for you from the library", function () { openList(discover()); });
    add("Collections", "Books that belong together", function () { openList(collections()); });
    add("Want to read", "Your Hardcover shelf", showWant);
    add("Free books", "Classics, free to add", function () { showFree(""); });
    add("Back up now", backupText(), function () { runTool("NC_BACKUP"); });
    add("Settings", String(NC.device || "").replace(/ \(Amazon reader\)$/, "") + " · " + (NC.user || "?"), function () { openScreen(settings()); });
    return out;
  } });
}

function settings() {
  return menuScreen({ title: "Settings", rows: function () {
    var out = [];
    var add = function (title, small, tap) { out.push({ title: title, small: [small], tap: tap }); };
    add("Downloads go to " + (stored("nc-dest") === "koreader" ? "KOReader" : "the Kindle library"), "Tap to change", function () { runTool("NC_DEST"); });
    add("Books I hid", "Show them again", showHidden);
    add("Restore books", "From NovelCheck's backup of this Kindle", function () { runTool("NC_RESTORE"); });
    add("Install the KOReader plugin", "NovelCheck inside KOReader, signed in as you", function () { runTool("NC_PLUGIN"); });
    add("Delete crash logs", "Error reports the Kindle's own software leaves", function () { runTool("NC_CRASH"); });
    add("Something not working?", "Send a check of this Kindle to NovelCheck", sendCheck);
    add("Version " + (NC.version || "?"), updateText, function () { updateText = "Looking for a new version…"; drawScreen(); checkUpdate(); });
    return out;
  } });
}

// sortScreen is behind Sort on a list: getting all its books, the order, and which books show
function sortScreen(list) {
  return menuScreen({ title: "Sort and show", rows: function () {
    var out = [], books = shown(list), missing = [], i;
    for (i = 0; i < books.length; i++) if (books[i].url && !onKindle(books[i])) missing.push(books[i]);
    if (missing.length) out.push({ title: "Get all " + missing.length + " that are not here", small: ["They download one after another"], tap: function () {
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
