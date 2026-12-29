// Kindle page (main menu): one e-reader at a time (the KOReader plugin's and the Kindle app's reports together, or an Xteink's),
// its books with cover, spice level and progress, the ones that left it, and what you can ask it to do.
import { get, post } from "./api.js";
import { esc, attempt, canManage } from "./ui.js";
import { ago } from "./progress.js";
import { renderLeftBooks } from "./leftbooks.js";
import { renderKindleTasks } from "./kindletasks.js";
import { pepperChip } from "./peppers.js";
import { noCover } from "./covers.js";
import { kindleTabsHTML, renderKindleSetup } from "./kindlesetup.js";
import { kindOf, versionOf, KIND_NAME } from "./kindlegroups.js";

// A file name made readable: a store's tag in front ("_OceanofPDF.com_"), underscores for spaces and the file ending go.
export function niceTitle(t) {
  return String(t || "").replace(/_?OceanofPDF\.com_?/gi, " ").replace(/\.(epub|mobi|azw3?|pdf|kfx)$/i, "").replace(/_/g, " ").replace(/\s+/g, " ").trim() || String(t || "");
}
const FILTERS = [
  ["all", "All", () => true],
  ["file", "Downloaded", (b) => b.format !== "cloud"],
  ["cloud", "Amazon cloud", (b) => b.format === "cloud"],
  ["nolib", "Not in your library", (b) => !b.id],
  ["0", "Spice 0–1", (b) => b.level != null && b.level < 2],
  ["closed", "Spice 2–3", (b) => b.level != null && b.level >= 2 && b.level < 4],
  ["open", "Spice 4–5", (b) => b.level != null && b.level >= 4],
  ["none", "Not rated", (b) => b.level == null],
];

function rowHTML(b) {
  const pct = Math.round((b.percent || 0) * 100);
  const chip = b.level != null ? pepperChip(b.level)
    : b.id ? `<span class="chip-wait">Being rated…</span>` : `<span class="chip-none">Not in your library</span>`;
  const name = esc(niceTitle(b.title));
  return `<li class="flex items-center gap-3 py-2">
    ${b.id ? `<img class="h-16 w-11 shrink-0 rounded object-cover" loading="lazy" alt="" src="/api/books/${b.id}/cover">` : `${noCover("h-16 w-11")}`}
    <span class="min-w-0 flex-1"><b class="block truncate">${b.id ? `<a href="#/library?book=${b.id}" class="hover:underline">${name}</a>` : name}</b>
      <span class="block truncate text-xs text-slate-400">${esc(b.author || "Unknown author")}</span>
      ${chip} <span class="chip-none">${b.format === "cloud" ? "Amazon cloud" : "Downloaded"}</span>
      ${b.id && b.filename ? `<button type="button" class="btn-ghost px-2 py-0 text-xs" data-wrong="${b.id}" data-device="${esc(b.device)}" data-file="${esc(b.filename)}" data-md5="${esc(b.md5 || "")}">Wrong book?</button>` : ""}
      ${pct > 0 && b.format !== "cloud" ? `<span class="mt-1 block h-1 rounded bg-slate-800"><span class="block h-1 rounded bg-indigo-500" data-w="${pct}"></span></span>` : ""}</span></li>`;
}

// whatsOn says which NovelCheck parts are on a Kindle and how they share the work.
function whatsOn(ds) {
  const has = (k) => ds.some((d) => kindOf(d) === k), app = has("app"), plugin = has("plugin");
  if (has("xteink")) return "NovelCheck syncs and backs this reader up when it is opened there. As the reader's sleep screen (More, then Settings, in the app) it also sends your place and reading time a few minutes after the reader went to sleep.";
  if (app && plugin) return "Both are on this Kindle. The KOReader plugin backs it up and syncs your reading; the Kindle app picks books and shows your Amazon library. Either works alone.";
  if (app) return "Only the Kindle app is on this Kindle. To read in KOReader too, open the app, then More > Settings > Install the KOReader plugin.";
  return "Only the KOReader plugin is on this Kindle. To use NovelCheck from the Kindle's home screen too, open KOReader's NovelCheck icon, then More > Settings > Install the Kindle app.";
}

export async function renderKindle(view, state) {
  if (new URLSearchParams(location.hash.split("?")[1] || "").get("tab") === "setup") return renderKindleSetup(view, state);
  view.innerHTML = `${kindleTabsHTML("books")}<h1 class="page-title mb-1">Kindle</h1><div id="k-who"></div><div id="k-body"><p class="text-slate-400">Loading…</p></div>`;
  const people = canManage(state.user) ? await get("/api/admin/users").catch(() => []) : []; // a parent can look at a kid's Kindle
  let user = sessionStorage.getItem("nc-kindle-user") || "";
  const who = view.querySelector("#k-who");
  if (Array.isArray(people) && people.length > 1) {
    who.innerHTML = `<label class="mb-2 block text-sm text-slate-400">Whose e-reader <select id="k-user" class="input ml-1 py-1"><option value="">Mine</option>
      ${people.map((p) => `<option value="${p.id}" ${String(p.id) === user ? "selected" : ""}>${esc(p.username)}</option>`).join("")}</select></label>`;
    who.querySelector("#k-user").onchange = (e) => { user = e.target.value; sessionStorage.setItem("nc-kindle-user", user); draw(); };
  }
  const qs = (extra) => [user ? `user=${encodeURIComponent(user)}` : "", extra].filter(Boolean).join("&");
  async function draw() {
    const body = view.querySelector("#k-body");
    const s = await attempt(() => get("/api/me/kindles?" + qs("")));
    if (!s) return;
    show(body, s);
  }
  draw();
  function show(body, s) {
  const devices = s.devices || [], links = s.links || {};
  const groups = new Map();
  for (const d of devices) {
    const g = links[d.name] || d.name;
    groups.set(g, [...(groups.get(g) || []), d]);
  }
  if (!groups.size) {
    body.innerHTML = `<div class="card text-sm text-slate-300">No e-reader has reported yet. Install the KOReader plugin, the Kindle app or the Xteink app from <a href="#/kindle?tab=setup" class="underline">Setup</a>, then press Sync now on it.</div>`;
    return;
  }
  const names = [...groups.keys()];
  const saved = sessionStorage.getItem("nc-kindle");
  let current = names.includes(saved) ? saved : names[0];
  let filter = ""; // "" until the first look: Downloaded when the Kindle has books on it, else All

  async function paint() {
    const ds = groups.get(current);
    const r = await attempt(() => get("/api/me/kindle-library?" + qs("kindle=" + encodeURIComponent(current))));
    const books = (r && r.books) || [];
    if (!filter) filter = books.some((b) => b.format !== "cloud") ? "file" : "all";
    const test = FILTERS.find((f) => f[0] === filter)[2];
    const shown = books.filter(test);
    const last = Math.max(...ds.map((d) => d.reported_at || 0));
    const xteink = ds.some((d) => kindOf(d) === "xteink"), newest = { app: s.app_latest, xteink: s.xteink_latest };
    const cloud = books.filter((b) => b.format === "cloud").length, it = xteink ? "reader" : "Kindle";
    body.innerHTML = `${names.length > 1 ? `<label class="mb-2 block text-sm text-slate-400">E-reader <select id="k-pick" class="input ml-1 py-1">${names.map((n) => `<option ${n === current ? "selected" : ""}>${esc(n)}</option>`).join("")}</select></label>` : ""}
      <div class="card mb-3 text-sm"><b>${esc(current)}</b>
        ${ds.map((d) => `<span class="${(newest[kindOf(d)] || versionOf(d)) !== versionOf(d) ? "chip-wait" : "chip-none"}">${KIND_NAME[kindOf(d)]} ${esc(versionOf(d))}</span>`).join(" ")}
        <p class="mt-1 text-xs text-slate-400">${whatsOn(ds)}</p>
        <p class="text-xs text-slate-400">Last report ${esc(ago(last))} · ${books.length - cloud} on this ${it}${xteink ? "" : ` · ${cloud} only in the Amazon library`}</p></div>
      <div class="mb-2 flex flex-wrap gap-1">${FILTERS.filter(([k]) => !xteink || k !== "cloud").map(([k, label]) => `<button type="button" data-f="${k}" class="chip-filter${k === filter ? " on" : ""}">${label}</button>`).join("")}</div>
      <ul class="card divide-y divide-slate-800">${shown.map(rowHTML).join("") || `<li class="py-2 text-sm text-slate-400">No books match.</li>`}</ul>
      <section id="k-left" class="mt-4"></section>
      <section class="card mt-4 space-y-2"><h2 class="font-semibold">Ask this ${it} to…</h2><div id="k-tasks"></div></section>`;
    body.querySelectorAll("[data-w]").forEach((e) => (e.style.width = e.dataset.w + "%")); // inline style="" is refused by the page policy
    body.querySelector("#k-pick")?.addEventListener("change", (e) => { current = e.target.value; sessionStorage.setItem("nc-kindle", current); paint(); });
    body.querySelectorAll("[data-f]").forEach((b) => b.addEventListener("click", () => { filter = b.dataset.f; paint(); }));
    body.querySelectorAll("[data-wrong]").forEach((b) => { // "Wrong book?" (your own Kindle): a second tap unlinks it for good
      if (user) return b.remove(); // someone else's Kindle: their choice, from their account
      b.addEventListener("click", async () => {
        if (!b.dataset.sure) {
          b.dataset.sure = "1";
          b.textContent = "Tap again: it isn't this book";
          return;
        }
        const d = b.dataset;
        if (await attempt(() => post("/api/me/kindle-match", { kind: "device", device: d.device, filename: d.file, md5: d.md5, wrong: Number(d.wrong) }), "Unlinked. It stays unmatched until you pick the right book.")) paint();
      });
    });
    if (!user) renderLeftBooks(body.querySelector("#k-left")); // the books that left are shown for your own Kindle
    const plugin = ds.find((d) => kindOf(d) === "plugin");
    renderKindleTasks(body.querySelector("#k-tasks"), (plugin || ds[0]).name, user, people);
  }
  paint();
  }
}