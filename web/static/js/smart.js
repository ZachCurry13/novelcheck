// Find that book: search what happens in the books NovelCheck has read, or pick a theme (a holiday, a setting, a
// trope). A theme lists only books where it is a real part of the story. Admins switch the background reading here.
import { shelfTabsHTML } from "./shelftabs.js";
import { get, put } from "./api.js";
import { esc, attempt } from "./ui.js";
import { coverImg } from "./covers.js";

const bookHTML = (b) => `<li class="flex gap-3 border-t border-slate-800 py-2"><a href="#/library?book=${b.id}">${coverImg(b.id, "h-16 w-11")}</a>
  <span class="min-w-0"><a href="#/library?book=${b.id}" class="block font-semibold">${esc(b.title)}</a><span class="block text-sm text-slate-400">${esc(b.author)}</span>
  <span class="block text-xs text-slate-400">${b.themes.slice(0, 4).map((t) => `${esc(t.label)} ${Math.round(t.share * 100)}%`).join(" · ")}</span></span></li>`;

function statusHTML(s, admin) {
  const now = s.now ? `${esc(s.now)} (part ${s.part + 1} of ${s.parts}).` : s.on && s.waiting_for ? `Waiting for ${esc(s.waiting_for)}.` : s.on ? "Nothing left to read." : "Reading is off.";
  return `<div class="card mb-3 p-3 text-sm"><p><b>${s.read}</b> of ${s.total} books read${s.failed ? ` · ${s.failed} couldn't be read` : ""}${s.to_check ? ` · ${s.to_check} still to check for heavy scenes` : ""}. ${now}</p>
    ${admin ? `<label class="mt-1 flex items-start gap-2"><input type="checkbox" data-on class="mt-1" ${s.on ? "checked" : ""}> <span>Read books for the smart library in the background. Uses only the AI on your own computers, books on a Nightstand first; a long novel can take half an hour or more, and Deep Scans go first. Then it looks for heavy scenes, which takes about as long again: in Nightstand books right away, in the others when every book is read.</span></label>` : ""}</div>`;
}

export async function renderSmart(view) {
  const params = new URLSearchParams(location.hash.split("?")[1] || "");
  view.innerHTML = `${shelfTabsHTML("smart")}<h1 class="page-title mb-1">Find that book</h1>
    <p class="mb-3 text-sm text-slate-400">Describe what happens, or pick what it's about. Only books NovelCheck has read are searched.</p>
    <div id="sm-status"></div>
    <form id="sm-form" class="mb-3 flex gap-2"><input name="q" class="input flex-1" placeholder="a girl finds a door in a tree" aria-label="What happens in the book"><button class="btn-primary">Search</button></form>
    <div id="sm-themes" class="mb-3"></div><ul id="sm-list"></ul>`;
  const list = view.querySelector("#sm-list");
  const show = async (query) => {
    list.innerHTML = `<li class="text-slate-400">Looking…</li>`;
    const d = await get(`/api/smart/books?${query}`).catch(() => null);
    list.innerHTML = !d ? `<li class="text-slate-400">Couldn't search just now.</li>` : d.books.length ? d.books.map(bookHTML).join("") : `<li class="text-sm text-slate-400">No read book matches.</li>`;
  };
  view.querySelector("#sm-form").onsubmit = (e) => { e.preventDefault(); show(`q=${encodeURIComponent(e.target.q.value)}`); };
  const d = await get("/api/smart").catch(() => null);
  if (!d || !view.isConnected) return;
  view.querySelector("#sm-status").innerHTML = statusHTML(d.status, d.admin);
  view.querySelector("[data-on]")?.addEventListener("change", (e) => attempt(() => put("/api/admin/settings", { smart_read: e.target.checked ? "true" : "false" }), e.target.checked ? "Reading is on" : "Reading is off"));
  const groups = [...new Set(d.themes.map((t) => t.group))];
  view.querySelector("#sm-themes").innerHTML = groups.map((g) => `<p class="mt-2 text-sm font-semibold">${esc(g)}</p><p class="flex flex-wrap gap-1">${d.themes.filter((t) => t.group === g).map((t) => `<button type="button" class="chip-filter" data-theme="${t.key}">${esc(t.label)} · ${t.books}</button>`).join("")}</p>`).join("");
  view.querySelector("#sm-themes").onclick = (e) => {
    const b = e.target.closest("[data-theme]");
    if (b) show(`theme=${b.dataset.theme}`);
  };
  if (params.get("theme")) show(`theme=${encodeURIComponent(params.get("theme"))}`);
}
