// 🆓 Free books: look through Project Gutenberg's public-domain books (search, or a subject) and add one to the family library with a tap.
import { discoverTabsHTML } from "./discovertabs.js";
import { get, post } from "./api.js";
import { esc, attempt } from "./ui.js";

const SUBJECTS = ["Adventure", "Classics", "Fantasy", "Fairy tales", "Historical fiction", "Horror", "Humor", "Love stories", "Mystery", "Philosophy", "Poetry", "Science fiction", "Short stories"];

export async function renderFreeBooks(view, state) {
  let q = "", topic = "Classics", page = 1;
  view.innerHTML = `${discoverTabsHTML("free", state.user)}<h1 class="page-title mb-1">Free books</h1>
    <p class="mb-3 max-w-3xl text-sm text-slate-400">Books in the public domain from Project Gutenberg. Add one and it goes into the family library like any other book.</p>
    <form id="free-form" class="mb-3 flex flex-wrap gap-2"><input id="free-q" class="input min-w-0 flex-1" placeholder="Search by title or author" maxlength="100"><button class="btn-primary">Search</button></form>
    <div id="free-topics" class="mb-4 flex flex-wrap gap-1.5">${SUBJECTS.map((s) => `<button type="button" data-topic="${esc(s)}" class="btn-ghost py-0.5 text-sm">${esc(s)}</button>`).join("")}</div>
    <div id="free-list" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"></div><p id="free-note" class="mt-3 text-sm text-slate-400"></p>
    <button type="button" id="free-more" class="btn-secondary mt-3 hidden">Show more</button>`;
  const list = view.querySelector("#free-list"), note = view.querySelector("#free-note"), more = view.querySelector("#free-more");
  const mark = () => view.querySelectorAll("#free-topics [data-topic]").forEach((b) => b.classList.toggle("btn-secondary", !q && b.dataset.topic === topic));
  let canAdd = false;
  const load = async (append) => {
    if (!append) { list.innerHTML = ""; page = 1; }
    note.textContent = "Looking…";
    more.classList.add("hidden");
    const d = await attempt(() => get(`/api/free/browse?q=${encodeURIComponent(q)}&topic=${encodeURIComponent(q ? "" : topic)}&page=${page}`));
    note.textContent = "";
    if (!d) { note.textContent = "The free library isn't answering. Try again in a minute."; return; }
    canAdd = d.can_add;
    list.insertAdjacentHTML("beforeend", d.items.map((b) => `<div class="card flex gap-3" data-title="${esc(b.title)}" data-author="${esc(b.author)}">
      <img src="/api/free/cover/${b.id}" alt="" loading="lazy" class="h-28 w-20 shrink-0 rounded object-cover bg-slate-800" onerror="this.style.visibility='hidden'">
      <div class="min-w-0 flex-1"><p class="font-semibold">${esc(b.title)}</p><p class="text-sm text-slate-400">${esc(b.author || "Unknown")}</p>
      ${canAdd ? `<button type="button" data-add class="btn-primary mt-2 py-1 text-sm">Add to the library</button>` : `<p class="mt-2 text-xs text-slate-500">An admin has to switch on adding books for you.</p>`}</div></div>`).join(""));
    if (!list.children.length) note.textContent = "Nothing found. Try another word.";
    more.classList.toggle("hidden", !d.more);
  };
  view.querySelector("#free-form").onsubmit = (e) => { e.preventDefault(); q = view.querySelector("#free-q").value.trim(); mark(); load(false); };
  view.querySelector("#free-topics").onclick = (e) => {
    const b = e.target.closest("[data-topic]");
    if (!b) return;
    topic = b.dataset.topic; q = ""; view.querySelector("#free-q").value = ""; mark(); load(false);
  };
  more.onclick = () => { page++; load(true); };
  list.onclick = async (e) => {
    const btn = e.target.closest("[data-add]");
    if (!btn) return;
    const card = btn.closest("[data-title]");
    btn.disabled = true;
    btn.textContent = "Adding…";
    const ok = await attempt(() => post("/api/free/add", { title: card.dataset.title, author: card.dataset.author }), "Added to the library; it shows up in a minute");
    btn.textContent = ok ? "Added" : "Add to the library";
    btn.disabled = !!ok;
  };
  mark();
  load(false);
}
