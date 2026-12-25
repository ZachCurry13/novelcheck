// All highlights: every passage and note from the e-readers, across books, newest first, with a search box. A book's own ones are on
// its page (bookhighlights.js).
import { get } from "./api.js";
import { statsTabsHTML } from "./statstabs.js";
import { esc } from "./ui.js";

function listHTML(items) {
  if (!items.length) return `<p class="text-sm text-slate-400">No highlights found. The ones you make in KOReader arrive with the NovelCheck plugin's sync, and passages you send from an Xteink with its To NovelCheck button.</p>`;
  let last = 0;
  return items.map((h) => {
    const head = h.book_id !== last ? `<h2 class="mt-4 font-semibold"><a href="#/library?book=${h.book_id}">${esc(h.title)}</a> <span class="text-sm font-normal text-slate-400">${esc(h.author)}</span></h2>` : "";
    last = h.book_id;
    return `${head}<blockquote class="card mt-2 space-y-1 p-3">${h.text ? `<p>${esc(h.text)}</p>` : ""}
      ${h.note ? `<p class="text-sm text-slate-400">Note: ${esc(h.note)}</p>` : ""}
      <p class="text-xs text-slate-400">${[h.chapter, h.page && `page ${h.page}`, h.taken_at && h.taken_at.slice(0, 10)].filter(Boolean).map(esc).join(" · ")}</p></blockquote>`;
  }).join("");
}

export async function renderHighlights(view) {
  view.innerHTML = `${statsTabsHTML("highlights")}<h1 class="mb-1 page-title">Highlights</h1>
    <input id="hl-q" class="input mb-2" placeholder="Search highlights, notes, titles…" aria-label="Search highlights">
    <div id="hl-list"><p class="text-slate-400">Loading…</p></div>`;
  const box = view.querySelector("#hl-list");
  let timer = 0;
  const load = async (q = "") => {
    const d = await get(`/api/me/highlights?q=${encodeURIComponent(q)}`).catch(() => null);
    if (!view.isConnected) return;
    box.innerHTML = d ? listHTML(d.highlights) : `<p class="text-slate-400">Couldn't load your highlights just now.</p>`;
  };
  view.querySelector("#hl-q").addEventListener("input", (e) => {
    clearTimeout(timer);
    timer = setTimeout(() => load(e.target.value.trim()), 300);
  });
  await load();
}
