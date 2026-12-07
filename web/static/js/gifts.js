// Gift lists: each family member's books they'd like as presents. On someone else's list you can tap "I'll buy this";
// the person it's for never sees who is buying, or whether anyone is.
import { get, post, del } from "./api.js";
import { esc, attempt } from "./ui.js";

function itemHTML(g, mine) {
  const pep = g.spice != null ? ` <span class="text-sm text-slate-400">· 🌶 ${g.spice}</span>` : "";
  const warn = !mine && g.above_limit ? `<span class="block text-sm text-amber-300">⚠ Above the spice level ${esc(g.for_name)} chose</span>` : "";
  const buy = mine ? `<button type="button" data-rm="${g.id}" class="btn-ghost py-1 text-sm">Remove</button>`
    : g.buying_it ? `<span class="chip-none text-emerald-300">🎁 You're buying this</span> <button type="button" data-unbuy="${g.id}" class="btn-ghost py-1 text-sm">Undo</button>`
      : g.bought ? `<span class="chip-none">🎁 Someone's buying this</span>`
        : `<button type="button" data-buy="${g.id}" class="btn-secondary py-1 text-sm">I'll buy this</button>`;
  return `<li class="flex flex-wrap items-center justify-between gap-2 border-t border-slate-700 py-2">
    <span class="min-w-0"><b>${esc(g.title)}</b>${g.author ? ` <span class="text-sm text-slate-400">· ${esc(g.author)}</span>` : ""}${pep}${warn}
      ${g.note ? `<span class="block text-sm text-slate-400">${esc(g.note)}</span>` : ""}</span>
    <span class="flex flex-wrap items-center gap-2">${buy}</span></li>`;
}

export async function renderGifts(view) {
  view.innerHTML = `<h1 class="mb-1 page-title">Gift lists</h1>
    <p class="mb-4 text-sm text-slate-400">Books each of you would like as a present. Tap "I'll buy this" on someone's list so nobody buys it twice; they never see who is buying, or whether anyone is.</p>
    <form id="gift-add" class="card mb-4 space-y-2 p-3"><b>Add to my list</b>
      <input name="title" class="input" placeholder="Title" maxlength="300" required aria-label="Title">
      <input name="author" class="input" placeholder="Author (optional)" maxlength="200" aria-label="Author">
      <input name="note" class="input" placeholder="Note, e.g. hardcover (optional)" maxlength="300" aria-label="Note">
      <button class="btn-primary">Add</button></form>
    <div id="gift-lists" class="space-y-3"><p class="text-slate-400">Loading…</p></div>`;
  const box = view.querySelector("#gift-lists");
  const load = async () => {
    const data = await get("/api/gifts").catch(() => null);
    if (!view.isConnected) return;
    if (!data) return (box.innerHTML = `<p class="text-slate-400">Couldn't load the gift lists just now.</p>`);
    const people = new Map();
    for (const g of data.gifts) people.set(g.for_user, [...(people.get(g.for_user) || []), g]);
    if (!people.has(data.me)) people.set(data.me, []);
    box.innerHTML = [...people].sort(([a], [b]) => (a === data.me ? -1 : b === data.me ? 1 : 0)).map(([uid, list]) => {
      const mine = uid === data.me;
      return `<section class="card p-3"><h2 class="text-lg font-semibold">${mine ? "My list" : `${esc(list[0].for_name)}'s list`}
        <span class="text-sm font-normal text-slate-400">${list.length} ${list.length === 1 ? "book" : "books"}</span></h2>
        ${list.length ? `<ul>${list.map((g) => itemHTML(g, mine)).join("")}</ul>` : `<p class="text-sm text-slate-400">${mine ? "Nothing yet. Add a book above." : "Nothing on it yet."}</p>`}
        ${mine ? "" : `<details data-ideas="${uid}" class="mt-2"><summary class="cursor-pointer text-sm text-slate-400">Ideas from their wishlist, within the spice level they chose</summary><div class="mt-1 text-sm">Loading…</div></details>`}</section>`;
    }).join("");
    box.querySelectorAll("[data-ideas]").forEach((d) => d.addEventListener("toggle", async () => {
      if (!d.open || d.dataset.done) return;
      d.dataset.done = "1";
      const r = await get(`/api/gifts/ideas?for=${d.dataset.ideas}`).catch(() => null);
      d.lastElementChild.innerHTML = !r ? "Couldn't load the ideas." : r.ideas.length
        ? `<ul>${r.ideas.map((i) => `<li class="py-1"><a href="#/library?book=${i.book_id}" class="font-semibold">${esc(i.title)}</a> <span class="text-slate-400">· ${esc(i.author)}${i.spice != null ? ` · 🌶 ${i.spice}` : ""}${i.format ? ` · ${esc(i.format)}` : ""}</span></li>`).join("")}</ul>`
        : "Nothing on their wishlist fits right now.";
    }));
  };
  view.querySelector("#gift-add").addEventListener("submit", async (e) => {
    e.preventDefault();
    const f = new FormData(e.target);
    if (await attempt(() => post("/api/gifts", { title: f.get("title"), author: f.get("author"), note: f.get("note") }), "Added to your gift list")) {
      e.target.reset();
      load();
    }
  });
  box.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-buy],[data-unbuy],[data-rm]");
    if (!b) return;
    const d = b.dataset;
    if (d.buy) await attempt(() => post(`/api/gifts/${d.buy}/buy`), "Marked: you're buying it");
    else if (d.unbuy) await attempt(() => del(`/api/gifts/${d.unbuy}/buy`), "Taken back");
    else await attempt(() => del(`/api/gifts/${d.rm}`), "Removed");
    load(); // the list as it now stands, also when someone else got there first
  });
  await load();
}
