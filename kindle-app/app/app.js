/* NovelCheck Kindle app: the start, the tabs and the Kindle's own ⋯ menu. ES5 only (see kindle.js). */
// The Kindle's own helper (KindleForge's utild) saves books and reads the library; without an answer from it nothing can.
var HELPER_HINT = "This Kindle's helper isn't answering. Open KindleForge once (it starts the helper), then open NovelCheck again. Without KindleForge on this Kindle the app can't save books or read its library.";

var TABS = { "reading": reading, "up-next": nightstand, "new": newBooks, "search": function () { return search(""); }, "more": more };
function tab(name) {
  note("");
  screens = [TABS[name]()];
  load(screens[0]);
  drawScreen();
}

// menuPick runs what was chosen in the Kindle's own ⋯ menu (kindle.js chrome).
function menuPick(id) {
  if (id === "NC_CHECK") return sendCheck();
  if (TOOLS[id] || id === "NC_HIDDEN" || id === "NC_DEST") return runTool(id);
  if (id === "NC_SYNC") return syncNow(true);
  if (id === "NC_RELOAD") window.location.reload();
}
// sendCheck has the Kindle check itself and send the result to NovelCheck ("Something not working?").
function sendCheck() {
  if (!run("sh /mnt/us/extensions/novelcheck-app/check.sh")) return note("The check needs KindleForge's helper. Open KindleForge once, then try again.");
  note("Checking this Kindle… A message appears when it's done, and the result goes to NovelCheck.");
}

// paintSynced says how long ago the last sync was ("Synced 2 h ago"), in bold when that is long.
function paintSynced() {
  var at = +stored("nc-synced") || 0;
  $("synced").className = new Date().getTime() - at > 43200000 ? "stale" : "";
  $("synced").textContent = at ? "Synced " + ago(at) : "Not synced yet";
}

window.addEventListener("resize", function () {
  if (document.activeElement && document.activeElement.tagName === "INPUT") return; // only the keyboard coming up
  applyScale();
  if (screens.length) drawScreen();
});
setInterval(paintPages, 1500); // a book's page grows while its cover loads
if (window.kindle && window.kindle.appmgr) window.kindle.appmgr.ongo = chrome; // the Kindle shows the app: set its top bar

document.addEventListener("DOMContentLoaded", function () {
  applyScale();
  chrome();
  if (!NC.server) return signin(); // installed from KindleForge: asks for the sign-in once
  // its own name ("Sam Paperwhite (Amazon reader)"), so the plugin's report of the same Kindle is never replaced
  if (!/ \(Amazon reader\)$/.test(NC.device)) NC.device = (NC.device || "Kindle") + " (Amazon reader)";
  state.show = stored("nc-show") || "";
  $("title").onclick = goBack;
  $("report").onclick = function () { syncNow(true); };
  $("prev").onclick = function () { turn(-1); };
  $("next").onclick = function () { turn(1); };
  $("note").onclick = function () { note(""); };
  $("find").onsubmit = function (e) {
    e.preventDefault();
    $("q").blur();
    nowScreen().find($("q").value.replace(/^\s+|\s+$/g, ""));
  };
  var tabs = $("tabs").children;
  for (var i = 0; i < tabs.length; i++) tabs[i].onclick = function () { tab(this.getAttribute("data-tab")); };
  paintSynced();
  setInterval(paintSynced, 60000);
  logLine("app " + NC.version + " opened as " + NC.device);
  if (!stored("nc-tidy-1") && run("rm -f '/mnt/us/documents/NovelCheck-check.txt' '/mnt/us/documents/NovelCheck-Check.sh'; lipc-set-prop com.lab126.scanner doFullScan 1")) {
    keep("nc-tidy-1", "1"); // app 1.2.0 put a check "book" and its result in the library: take them out once
  }
  tab("reading");
  checkUpdate();
  setTimeout(warmCache, 6000); // keep the Kindle's books and their ratings for when there is no Wi-Fi
  syncNow(false); // by itself, at most every hour
  setTimeout(function () { run("sh /mnt/us/extensions/novelcheck-app/nc-bg.sh start"); }, 60000); // after the sync's own commands; the copy of new books that goes on while the app is closed
});
