// Free books: the catalogs an admin adds (OPDS: Standard Ebooks, a library's, a friend's Calibre-Web), one card each with its options.
// Shown at the bottom of the page.
import { get, put, post } from "./api.js";
import { esc, attempt } from "./ui.js";

const BLANK = { name: "", url: "", user: "", pass: "", auto: true, off: false, prio: 0, daily: 0 };

// Free, legal catalogs that work with NovelCheck, to add with one tap (checked 7 December 2026).
const SUGGESTED = [
  { name: "Unglue.it", url: "https://unglue.it/api/opds/epub/?order_by=popular", about: "books their authors released for free (the popular ones)" },
  { name: "Wolne Lektury", url: "https://wolnelektury.pl/opds/", about: "classics in Polish" },
];

export async function catalogEditor(host, onChange) {
  const d = await attempt(() => get("/api/admin/free-catalogs"));
  if (!d) return;
  const opts = document.createElement("div");
  host.before(opts);
  optionsCard(opts);
  let list = d.catalogs;
  const card = (c, i) => `<div class="rounded border border-slate-800 p-3" data-i="${i}">
    <div class="grid gap-2 sm:grid-cols-2"><input class="input" data-f="name" value="${esc(c.name)}" placeholder="Name" maxlength="40"><input class="input" data-f="url" value="${esc(c.url)}" placeholder="https://…/opds" maxlength="300">
    <input class="input" data-f="user" value="${esc(c.user || "")}" placeholder="User (if it needs one)" maxlength="80" autocomplete="off"><input class="input" data-f="pass" type="password" placeholder="${c.has_pass ? "Password saved (type to change)" : "Password (if it needs one)"}" maxlength="120" autocomplete="new-password">
    <label class="text-xs text-slate-400">Priority (lower is asked first)<input class="input mt-1" data-f="prio" type="number" min="0" max="99" value="${c.prio || 0}"></label>
    <label class="text-xs text-slate-400">Books a day (0: no limit)<input class="input mt-1" data-f="daily" type="number" min="0" max="500" value="${c.daily || 0}"></label></div>
    <label class="mt-2 flex items-center gap-2 text-sm"><input type="checkbox" data-f="on" ${c.off ? "" : "checked"}> On</label>
    <label class="flex items-center gap-2 text-sm"><input type="checkbox" data-f="auto" ${c.auto ? "checked" : ""}> Search it by itself: for wishes (a free copy found here is added for the wish) and when a book is checked</label>
    <p class="mt-2 flex flex-wrap items-center gap-2"><button type="button" data-save class="btn-secondary py-1 text-sm">${c.id ? "Save" : "Add the catalog"}</button>
    ${c.id ? `<button type="button" data-test class="btn-ghost py-1 text-sm">Test</button><button type="button" data-rm class="btn-ghost py-1 text-sm">Remove</button>` : ""}<span data-msg class="text-sm text-slate-400"></span></p></div>`;
  const draw = () => {
    host.innerHTML = `<details class="card mt-6"><summary class="cursor-pointer font-semibold">Other catalogs (admin)</summary>
      <p class="mt-2 text-sm text-slate-400">Add an OPDS catalog (for example a library's, or a Calibre-Web of your own; Standard Ebooks' feed, https://standardebooks.org/feeds/opds, wants a login from its Patrons Circle) and everyone can search it here. A password stays on the server. Only books from that catalog's own site are fetched. Add catalogs of books that are free to share (public domain or openly licensed).</p>
      <div class="mt-3 flex flex-wrap gap-2">${SUGGESTED.filter((g) => !list.some((c) => c.url === g.url)).map((g) => `<button type="button" data-suggest="${esc(g.url)}" class="btn-secondary py-1 text-sm" title="${esc(g.about)}">+ ${esc(g.name)} <span class="text-slate-400">${esc(g.about)}</span></button>`).join("")}</div>
      <p class="mt-2 text-xs text-slate-400">Standard Ebooks (beautifully made classics) is free to download on its own site: <a class="underline" href="https://standardebooks.org/ebooks" target="_blank" rel="noopener">standardebooks.org</a>.</p>
      <div class="mt-3 space-y-3">${[...list, BLANK].map(card).join("")}</div></details>`;
  };
  const read = (el, c) => {
    const v = (f) => el.querySelector(`[data-f="${f}"]`);
    return { ...c, name: v("name").value.trim(), url: v("url").value.trim(), user: v("user").value.trim(), pass: v("pass").value, prio: Number(v("prio").value) || 0,
      daily: Number(v("daily").value) || 0, off: !v("on").checked, auto: v("auto").checked };
  };
  const strip = ({ has_pass, ...c }) => c;
  const save = async (next) => {
    const r = await attempt(() => put("/api/admin/free-catalogs", { catalogs: next.map(strip) }), "Saved");
    if (r) { list = r.catalogs; draw(); onChange(); }
  };
  host.onclick = async (e) => {
    const sug = SUGGESTED.find((g) => g.url === e.target.closest("[data-suggest]")?.dataset.suggest);
    if (sug) return save([...list, { ...BLANK, name: sug.name, url: sug.url, auto: false }]);
    const el = e.target.closest("[data-i]");
    if (!el) return;
    const i = Number(el.dataset.i), c = list[i];
    if (e.target.closest("[data-rm]")) return save(list.filter((_, j) => j !== i));
    if (e.target.closest("[data-test]")) {
      const msg = el.querySelector("[data-msg]");
      msg.textContent = "Testing…";
      const r = await attempt(() => post("/api/admin/free-catalogs/test", { id: c.id }));
      msg.textContent = r ? (r.ok ? "✓ " : "✗ ") + r.message : "";
      return;
    }
    if (e.target.closest("[data-save]")) save(c ? list.map((x, j) => (j === i ? read(el, x) : x)) : [...list, read(el, BLANK)]);
  };
  draw();
}

// optionsCard: the automatic free copies of wished-for books (on or off, how many per half hour) and the daily limit for Project Gutenberg.
async function optionsCard(el) {
  const o = await attempt(() => get("/api/admin/free-options"));
  if (!o) return;
  el.innerHTML = `<details class="card mt-6"><summary class="cursor-pointer font-semibold">Automatic free copies (admin)</summary>
    <label class="mt-2 flex items-center gap-2 text-sm"><input type="checkbox" id="fo-auto" ${o.auto_wishes ? "checked" : ""}> Add the free copy of a wished-for book by itself (looked at every half hour)</label>
    <div class="mt-2 grid gap-2 sm:grid-cols-2"><label class="text-xs text-slate-400">Books added per half hour<input id="fo-pass" class="input mt-1" type="number" min="1" max="50" value="${o.per_pass}"></label>
    <label class="text-xs text-slate-400">Books a day from Project Gutenberg (0: no limit)<input id="fo-gut" class="input mt-1" type="number" min="0" max="1000" value="${o.gutenberg_daily}"></label></div>
    <p class="mt-2 flex items-center gap-2"><button type="button" id="fo-save" class="btn-secondary py-1 text-sm">Save</button><span id="fo-msg" class="text-sm text-slate-400"></span></p></details>`;
  el.querySelector("#fo-save").onclick = async () => {
    const r = await attempt(() => put("/api/admin/free-options", { auto_wishes: el.querySelector("#fo-auto").checked, per_pass: Number(el.querySelector("#fo-pass").value) || 5,
      gutenberg_daily: Number(el.querySelector("#fo-gut").value) || 0 }), "Saved");
    if (r) el.querySelector("#fo-msg").textContent = "Saved";
  };
}
