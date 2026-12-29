// Runs the Kindle app's scripts with a pretend browser: node testdata/app.js app
const fs = require("fs"), vm = require("vm"), assert = require("assert"), dir = process.argv[2];
const page = fs.readFileSync(dir + "/index.html", "utf8");
const names = [...page.matchAll(/<script src="([^"]+)"/g)].map((m) => m[1]).filter((n) => n !== "config.js");
assert.deepStrictEqual([...names].sort(), fs.readdirSync(dir).filter((n) => n.endsWith(".js")).sort(), "index.html loads every script");

const store = {}, answers = {};
const box = { console, setTimeout() {}, setInterval() {}, clearTimeout() {}, encodeURIComponent, navigator: { userAgent: "" }, NC: { server: "x", user: "sam", key: "k", device: "Kindle" },
  localStorage: { getItem: (k) => (k in store ? store[k] : null), setItem: (k, v) => (store[k] = String(v)), removeItem: (k) => delete store[k] },
  document: { addEventListener() {}, querySelectorAll: () => [] } };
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
