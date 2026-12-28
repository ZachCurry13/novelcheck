// Reading log: one day at a time, like a trip log. Each sitting with a book: when, how long, the pages, how far it
// moved, the device. "Measured" sittings come from KOReader's page turns or NovelCheck's reader; an Xteink measures too, but
// gives a book's time for the whole day (whole_day). "Estimated" ones come from a reader that only syncs its place (the Kindle
// app): their time is guessed from your pace in that book, and left out when there is no pace yet. The day is this device's own.
import { get } from "./api.js";
import { statsTabsHTML } from "./statstabs.js";
import { esc } from "./ui.js";
import { coverImg } from "./covers.js";
import { setBars } from "./progress.js";

const mins = (s) => (s >= 3600 ? `${Math.floor(s / 3600)} h ${Math.round((s % 3600) / 60)} min` : `${Math.max(1, Math.round(s / 60))} min`);
const clock = (t) => new Date(t * 1000).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
const pct = (f) => `${Math.round(f * 100)}%`;
const dayStart = (d) => new Date(d.getFullYear(), d.getMonth(), d.getDate());
const toKey = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;

function summaryHTML(list) {
  if (!list.length) return `<p class="text-slate-400">No reading logged this day.</p>`;
  const secs = list.reduce((n, s) => n + s.seconds, 0);
  const guessed = list.filter((s) => s.estimated).reduce((n, s) => n + s.seconds, 0);
  const pages = list.reduce((n, s) => n + s.pages, 0);
  const books = new Set(list.map((s) => s.book_id || s.title)).size;
  const measured = list.filter((s) => !s.estimated && !s.about && s.pages > 0);
  const per = measured.length ? Math.round(measured.reduce((n, s) => n + s.seconds, 0) / measured.reduce((n, s) => n + s.pages, 0)) : 0;
  const timed = list.filter((s) => !s.whole_day);
  const when = [timed.length ? `From ${clock(timed[0].started_at)} to ${clock(timed[timed.length - 1].ended_at)}` : "", guessed ? `${mins(guessed)} of it estimated` : "", per ? `${per} s a page when measured` : ""];
  return `<p>You read <b>${secs ? mins(secs) : "for an unknown time"}</b>${timed.length ? ` over ${timed.length} ${timed.length === 1 ? "sitting" : "sittings"}` : ""}${pages ? `, ${list.some((s) => (s.estimated || s.about) && s.pages) ? "about " : ""}<b>${pages} pages</b>` : ""} in ${books} ${books === 1 ? "book" : "books"}.</p>
    <p class="text-xs text-slate-400">${when.filter(Boolean).join(" · ")}</p>
    <div class="mt-2 grid grid-cols-3 gap-2 text-center">
      <div><b class="text-2xl tabular-nums">${secs ? mins(secs) : "?"}</b><span class="block text-xs text-slate-400">Reading</span></div>
      <div><b class="text-2xl tabular-nums">${pages || "?"}</b><span class="block text-xs text-slate-400">Pages</span></div>
      <div><b class="text-2xl tabular-nums">${per ? `${per} s` : "?"}</b><span class="block text-xs text-slate-400">Per page</span></div>
    </div>`;
}

function sessionHTML(s) {
  const moved = Math.max(0, s.to_pct - s.from_pct);
  const pace = !s.estimated && !s.about && s.pages > 0 ? `${Math.round(s.seconds / s.pages)} s a page` : s.estimated && s.seconds ? "at your pace in this book" : s.estimated ? "no pace yet for this book" : "";
  const len = s.seconds ? `${s.estimated ? "~" : ""}${mins(s.seconds)}` : "Time unknown";
  const pages = s.pages ? `${s.authors ? " · " : ""}${s.estimated || s.about ? "about " : ""}${s.pages} pages` : "";
  const cover = s.book_id ? coverImg(s.book_id, "h-16 w-11") : "";
  const card = s.estimated ? "card border border-dashed border-slate-600 p-3" : "card border-l-4 p-3";
  return `<li class="${card}"><${s.book_id ? `a href="#/library?book=${s.book_id}"` : "div"} class="flex gap-3">
    <span class="shrink-0">${cover}</span>
    <span class="min-w-0 flex-1">
      <span class="flex items-baseline justify-between gap-2"><b class="text-lg">${esc(len)}</b><span class="text-sm text-slate-400">${s.whole_day ? "in all that day" : clock(s.started_at)}</span></span>
      <span class="block truncate font-semibold">${esc(s.title || "A book")}</span>
      <span class="block truncate text-sm text-slate-400">${esc(s.authors || "")}${pages}${s.source === "audio" ? " · 🎧 listened" : ""}</span>
      ${s.whole_day ? "" : `<span class="mt-2 block h-2 overflow-hidden rounded-full bg-slate-800"><span class="block h-2 bg-indigo-400" data-left="${(s.from_pct * 100).toFixed(1)}" data-pct="${Math.max(moved * 100, 0.8).toFixed(1)}"></span></span>
      <span class="mt-1 flex justify-between text-xs text-slate-400"><span>${pct(s.from_pct)} → ${pct(s.to_pct)}</span><span>${pace}</span></span>`}
      <span class="mt-2 flex flex-wrap gap-2 text-xs"><span class="chip-none">${esc(s.device || "")}</span>${s.estimated ? `<span class="chip-none text-sky-300">Estimated</span>` : `<span class="chip-none text-emerald-300">Measured</span>`}</span>
    </span></${s.book_id ? "a" : "div"}></li>`;
}

export async function renderReadingLog(view) {
  const q = new URLSearchParams(location.hash.split("?")[1] || "");
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(q.get("day") || "");
  const day = m ? new Date(+m[1], +m[2] - 1, +m[3]) : dayStart(new Date());
  const next = new Date(day.getFullYear(), day.getMonth(), day.getDate() + 1), prev = new Date(day.getFullYear(), day.getMonth(), day.getDate() - 1);
  const isToday = toKey(day) === toKey(new Date());
  view.innerHTML = `${statsTabsHTML("readinglog")}<h1 class="mb-2 text-[1.375rem] leading-7">Reading log</h1>
    <div class="mb-3 flex items-center justify-between gap-2">
      <a href="#/readinglog?day=${toKey(prev)}" class="btn-secondary px-4" aria-label="Day before">‹</a>
      <b class="text-center">${day.toLocaleDateString([], { weekday: "long", month: "long", day: "numeric", year: "numeric" })}</b>
      ${isToday ? `<span class="btn-secondary px-4 opacity-60" aria-hidden="true">›</span>` : `<a href="#/readinglog?day=${toKey(next)}" class="btn-secondary px-4" aria-label="Day after">›</a>`}
    </div>
    <div id="rl-summary" class="card mb-3 p-3"><p class="text-slate-400">Loading…</p></div>
    <ul id="rl-list" class="space-y-2"></ul>
    <p class="mt-3 text-xs text-slate-400">Measured: the time came from KOReader, NovelCheck's reader or an Xteink's own statistics. An Xteink doesn't count pages, so its "about" pages come from how far your place moved. Estimated: the reader only sent where you were (the Kindle app, or an Xteink without the NovelCheck app), so the time is worked out from your pace in that book. Estimated time is never sent to Hardcover.</p>`;
  const from = Math.floor(day / 1000), to = Math.floor(next / 1000);
  const data = await get(`/api/me/reading-log?from=${from}&to=${to}`).catch(() => null);
  if (!view.isConnected) return;
  if (!data) {
    view.querySelector("#rl-summary").innerHTML = `<p class="text-slate-400">Couldn't load the reading log just now.</p>`;
    return;
  }
  const list = data.sessions || [];
  view.querySelector("#rl-summary").innerHTML = summaryHTML(list);
  view.querySelector("#rl-list").innerHTML = list.slice().reverse().map(sessionHTML).join("");
  setBars(view); // no inline styles allowed: widths and offsets are set here
  view.querySelectorAll("[data-left]").forEach((e) => (e.style.marginLeft = `${e.dataset.left}%`));
}
