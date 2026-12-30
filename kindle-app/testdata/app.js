// Runs the Kindle app's scripts with a pretend browser: node testdata/app.js app
const fs = require("fs"), vm = require("vm"), assert = require("assert"), dir = process.argv[2];
const page = fs.readFileSync(dir + "/index.html", "utf8");
const names = [...page.matchAll(/<script src="([^"]+)"/g)].map((m) => m[1]).filter((n) => n !== "config.js");
assert.deepStrictEqual([...names].sort(), fs.readdirSync(dir).filter((n) => n.endsWith(".js")).sort(), "index.html loads every script");

const store = {}, answers = {};
const box = { console, setTimeout() {}, setInterval() {}, clearTimeout() {}, encodeURIComponent, navigator: { userAgent: "" }, NC: { server: "x", user: "sam", key: "k", device: "Kindle" },
  localStorage: { getItem: (k) => (k in store ? store[k] : null), setItem: (k, v) => (store[k] = String(v)), removeItem: (k) => delete store[k] },
  document: { addEventListener() {}, querySelectorAll: () => [], createTextNode: (t) => ({ textContent: t }), createElement: (tag) => ({ tagName: tag.toUpperCase(), kids: [], appendChild(k) { this.kids.push(k); return k; } }) } };
box.window = box;
box.addEventListener = () => {};
vm.createContext(box);
for (const n of names) {
  const src = fs.readFileSync(dir + "/" + n, "utf8");
  const code = src.replace(/"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'/g, '""').replace(/\/\*[^]*?\*\/|\/\/.*/g, "");
  assert(!/=>|`|\b(let|const|class|async|await)\s+[\w${[]|\bPromise\b|\bfetch\(/.test(code), n + ": the Kindle's browser knows nothing newer than ES5");
  vm.runInContext(src, box, { filename: n });
}
const $ = (code) => JSON.parse(JSON.stringify(vm.runInContext(code, box) ?? null));

// where someone is in a book
const place = (b) => $("placeText(" + JSON.stringify({ id: 1, ...b }) + ")"), days = (n) => $("dayText(" + n + ")");
assert.strictEqual(place({ there: { percent: 46, device: "Kindle", day: days(0), here: true } }), "Read today");
assert.strictEqual(place({ there: { percent: 46, device: "Kindle", day: days(1), here: true } }), "Last read yesterday");
assert.strictEqual(place({ there: { percent: 46, device: "Kindle", day: "2026-03-05", here: true } }), "Last read Mar 5");
assert.strictEqual(place({ there: { percent: 12, device: "Sam's Xteink", day: days(0) } }), "12% on Sam's Xteink");
assert.strictEqual(place({ on_device: true }), "On Kindle");
assert.strictEqual(place({}), "Not on this Kindle");

// a long series name is cut, its number is not
assert.strictEqual($('seriesText("The Lost Logs #1.5")'), "The Lost Logs #1.5");
assert.match($('seriesText("The Complete Chronicles of the Harbormasters of Fallow Bay #11")'), /^The Complete .*… #11$/);

// the order and what shows
box.LIST = { books: [{ id: 1, title: "The Iron Quay", author: "Mara Ellison", level: 2, on_device: true }, { id: 2, title: "A Map", author: "Ada Finch" }, { id: 3, title: "Low Water", author: "Theo Marsh", level: 1 }] };
const ids = (set) => $(set + "; shown(LIST).map(function (b) { return b.id; })");
assert.deepStrictEqual(ids('sortKey = "recent"'), [1, 2, 3]);
assert.deepStrictEqual(ids('sortKey = "title"'), [1, 3, 2]);
assert.deepStrictEqual(ids('sortKey = "author"'), [1, 2, 3]);
assert.deepStrictEqual(ids('sortKey = "spice_up"'), [3, 1, 2]);
assert.deepStrictEqual(ids('state.show = "off"'), [3, 2]);
assert.deepStrictEqual(ids('state.levels = {"1": true}'), [3]);
assert.deepStrictEqual(ids('LIST.plain = true'), [1, 2, 3]);

// a series: the numbers without a book are put in, and it opens at the next one
box.api = (method, path, body, done) => done(null, answers[path.split("?")[0]], 200);
box.drawScreen = () => {};
answers["/kosync/plugin/series/7"] = { name: "Tidewater", next: 3, gaps: [{ at: 3, order: "3", place: "Book 3", missing: "Not in your library" }],
  books: [{ id: 1, order: "1", mine: "finished" }, { id: 2, order: "2", mine: "finished" }, { id: 3, order: "4", mine: "" }] };
$("showSeries(7)");
assert.deepStrictEqual($("nowScreen().books.map(function (b) { return b.order + (b.next ? '!' : '') + (b.missing || ''); })"), ["1", "2", "3Not in your library", "4!"]);
assert.deepStrictEqual($("[nowScreen().heading, nowScreen().right, nowScreen().start]"), ["Tidewater", "2 of 4 read", 3]);

// a book that leaves the Nightstand leaves the saved list and the one behind the screen too
$('cacheList("up-next", [{id: 1}, {id: 2}]); screens = [{cache: "up-next", books: [{id: 1}, {id: 2}]}, {book: {id: 1}}]; dropFromNightstand(1)');
assert.deepStrictEqual($('[cachedList("up-next").books, screens[0].books]'), [[{ id: 2 }], [{ id: 2 }]]);

// what can be done with a book from a list: one the library doesn't have can be asked for, once
const said = (e) => [e.textContent, ...(e.kids || []).map(said)].filter(Boolean).join(" "), find = (e, words) => (e.textContent === words ? e : (e.kids || []).map((k) => find(k, words)).find(Boolean));
const row = (b) => vm.runInContext("row(" + JSON.stringify({ title: "Low Water", ...b }) + ", {})", box), side = (b) => said(row(b).kids[0]);
assert.deepStrictEqual([{ id: 1 }, { id: 1, on_device: true }, { id: 1, no_file: true }, { id: 1, mine: "finished" }, { id: 1, have: false, missing: "Not in your library" }, { id: 1, have: false, missing: "x", asked: true }].map(side),
  ["Download", "On Kindle", "No file", "Finished", "Request", "Requested"]);
assert(!find(row({ missing: "Not in your library" }), "Request"), "nobody knows a book for this number");
let sent, notes = [];
box.api = (method, path, body, done) => { sent = method + " " + path + " " + JSON.stringify(body); done(null, {}, 200); };
box.note = (t) => notes.push(t);
box.sendLog = () => {};
$("screens = [{books: []}]");
find(row({ id: 8, missing: "Not in your library" }), "Request").onclick();
assert.strictEqual(sent, 'POST /kosync/plugin/wish {"book_id":8,"format":"ebook"}');
const button = (b) => { const e = row({ missing: "Not in your library", ...b }); return [side({ missing: "Not in your library", ...b }), (find(e, "Request") || find(e, "Requested")).disabled]; };
assert.deepStrictEqual([button({ id: 8 }), button({ id: 8, asked: true }), button({ id: 9 })], [["Requested", true], ["Requested", true], ["Request", false]]);
box.api = (method, path, body, done) => done("the server has a problem", null, 500);
find(row({ id: 9, missing: "Not in your library" }), "Request").onclick();
assert.deepStrictEqual(button({ id: 9 }), ["Request", false]);
box.api = (method, path, body, done) => done("on the wishlist already", null, 409);
find(row({ id: 10, missing: "Not in your library" }), "Request").onclick();
assert.deepStrictEqual(button({ id: 10 }), ["Requested", true]);
assert.match(notes[0], /^Asked for the ebook/);
assert.strictEqual(notes[1], "the server has a problem");
assert.match(notes[2], /^Asked for the ebook/);

// a download from a book's page: the page is asked for again (NovelCheck has put the book on the Nightstand), any other screen is not
box.run = () => true;
box.waitFor = (path, limit, done) => done("ok");
const pages = [], details = box.details, saveBook = (on) => $("screens = " + JSON.stringify(on) + "; save({ id: 5, title: 'Low Water' }, 'Low Water.azw3', function () {})");
box.details = (...a) => pages.push(a);
saveBook([{ books: [] }, { book: { id: 5 } }]);
saveBook([{ books: [] }, { book: { id: 6 } }]);
saveBook([{ books: [] }]);
assert.deepStrictEqual(pages, [[5, true]]);
assert(store["nc-got"] === '{"5":true}' && side({ id: 5 }) === "On Kindle");
box.details = details;

// the end of a book: its stars, whether the AI's level was right (a parent is asked), and the next one to read
box.showNow = () => { const m = box.document.createElement("main"); box.M = m; $("(function (s) { s.draw(M, s); })(nowScreen())"); return m; };
const finish = (ask) => {
  const calls = [];
  box.api = (method, path, body, done) => { calls.push([path.split("/").pop(), JSON.stringify(body)]); done(null, path.endsWith("/finish") ? { stars: 4, next: { id: 6, title: "The Iron Quay" }, ask_level: ask } : { ok: true }, 200); };
  $('screens = [{books: []}, finishScreen({id: 5, title: "Low Water", author: "Theo Marsh"})]');
  find(box.showNow(), "★ ★ ★ ★ ").onclick();
  return calls;
};
finish(null);
assert.strictEqual($("nowScreen().title"), "Read next", "nobody is asked who isn't a parent");
for (const [words, answer, note] of [["Yes, 2 is right", '{"level":2,"id":5}', "Thanks, that is noted."], ["No, 4: Explicit / Open Door", '{"level":4,"id":5}', "Thanks, that is noted."], ["Skip", '{"skip":true,"id":5}', ""]]) {
  const calls = finish({ id: 5, level: 2 }), m = box.showNow();
  assert.strictEqual($("nowScreen().title"), "Spice level");
  assert.match(said(m), /^Was the spice level right\? The AI said 2: Romantic\. Yes, 2 is right No, 0: No Romance No, 1: Sweet Romance No, 3: /);
  find(m, words).onclick();
  assert.deepStrictEqual([calls[1], notes.at(-1), $("nowScreen().title")], [["level", answer], note, "Read next"]);
}

// More: three tabs, and the chosen one stays
box.drawRows = (m, s, items, make) => items.forEach((i) => m.appendChild(make(i)));
const titles = () => { const m = box.document.createElement("main"); box.M = m; $("(function (s) { s.draw(M, s); })(nowScreen())"); return { m, on: said(m.kids[0].kids.find((k) => k.className === "on")), rows: m.kids.slice(1).map((r) => r.kids.find((k) => k.className === "what").kids[0].textContent) }; };
$("screens = [more()]");
let more = titles();
assert.deepStrictEqual([more.on, more.rows], ["Device", ["On this Kindle", "Back up now", "Restore books", "Delete crash logs"]]);
// the newest backup counts: the app's own, or one NovelCheck knows of (the background copy's, the KOReader plugin's)
const backup = (own, known) => { store["nc-last-bk"] = own * 1000; store["nc-srv-bk"] = known; return $("backupText()"); }, hours = (n) => Math.round(Date.now() / 1000) - n * 3600;
assert.deepStrictEqual([backup(0, 0), backup(hours(700), hours(3)), backup(hours(2), hours(90))], ["Not backed up yet", "Last: 3 h ago", "Last: 2 h ago"]);
$("nowScreen().page = 1");
find(more.m, "Books").onclick();
assert.strictEqual($("nowScreen().page"), 0, "a tab begins at its first page");
more = titles();
assert.deepStrictEqual([more.on, more.rows], ["Books", ["Discover", "Collections", "Want to read", "Free books", "Books I hid"]]);
find(more.m, "Settings").onclick();
more = titles();
assert.strictEqual(more.on, "Settings");
assert.match(more.rows.join(), /^Downloads go to the Kindle library,Install the KOReader plugin,Something not working\?,Version .*,Signed in as sam$/);
