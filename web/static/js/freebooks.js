// 🆓 Free books: look through Project Gutenberg's public-domain books (search, or a subject) and add one to the family library with a tap.
import { discoverTabsHTML } from "./discovertabs.js";
import { get, post } from "./api.js";
import { esc, attempt, canHere } from "./ui.js";
import { catalogEditor } from "./freecatalogs.js";

const SUBJECTS = ["Adventure", "Classics", "Fantasy", "Fairy tales", "Historical fiction", "Horror", "Humor", "Love stories", "Mystery", "Philosophy", "Poetry", "Science fiction", "Short stories"];

export async function renderFreeBooks(view, state) {
  let q = "", topic = "Classics", page = 1, source = "", cats = [];
  view.innerHTML = `${discoverTabsHTML("free", state.user)}<h1 class="page-title mb-1">Free books</h1>
    <p class="mb-3 max-w-3xl text-sm text-slate-400">Books in the public domain from Project Gutenberg. Add one and it goes into the family library like any other book.</p>
    <div id="free-source" class="mb-2"></div><form id="free-form" class="mb-3 flex flex-wrap gap-2"><input id="free-q" class="input min-w-0 flex-1" placeholder="Search by title or author" maxlength="100"><button class="btn-primary">Search</button></form>
    <div id="free-topics" class="mb-4 flex flex-wrap gap-1.5">${SUBJECTS.map((s) => `<button type="button" data-topic="${esc(s)}" class="btn-ghost py-0.5 text-sm">${esc(s)}</button>`).join("")}</div>
    <div id="free-list" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"></div><p id="free-note" class="mt-3 text-sm text-slate-400"></p>
    <button type="button" id="free-more" class="btn-secondary mt-3 hidden">Show more</button><div id="free-admin"></div>`;
  const list = view.querySelector("#free-list"), note = view.querySelector("#free-note"), more = view.querySelector("#free-more");
  const mark = () => view.querySelectorAll("#free-topics [data-topic]").forEach((b) => b.classList.toggle("btn-secondary", !q && b.dataset.topic === topic));
  let canAdd = false;
  const topics = view.querySelector("#free-topics");
  const drawSource = () => {
    view.querySelector("#free-source").innerHTML = `<label class="text-sm text-slate-400">Look in <select id="free-src" class="input ml-1 inline-block w-auto"><option value="">Project Gutenberg</option>${cats.map((c) => `<option value="${esc(c.id)}"${c.id === source ? " selected" : ""}>${esc(c.name)}</option>`).join("")}<option value="@librivox"${source === "@librivox" ? " selected" : ""}>LibriVox audiobooks (opens on their site)</option></select></label>`;
    topics.classList.toggle("hidden", !!source);
  };
  const loadCats = async () => { cats = ((await attempt(() => get("/api/free/catalogs"))) || { catalogs: [] }).catalogs; if (source !== "@librivox" && !cats.some((c) => c.id === source)) source = ""; drawSource(); };
  view.querySelector("#free-source").onchange = (e) => { source = e.target.value; drawSource(); list.innerHTML = ""; if (source && !q) note.textContent = source === "@librivox" ? "Type the start of a title to search LibriVox." : "Type a title or author to search this catalog."; else load(false); };
  const load = async (append) => {
    if (!append) { list.innerHTML = ""; page = 1; }
    note.textContent = "Looking…";
    more.classList.add("hidden");
    if (source && !q) { note.textContent = source === "@librivox" ? "Type the start of a title to search LibriVox." : "Type a title or author to search this catalog."; return; }
    const d = await attempt(() => get(source === "@librivox" ? `/api/free/librivox?q=${encodeURIComponent(q)}` : source ? `/api/free/catalog?id=${encodeURIComponent(source)}&q=${encodeURIComponent(q)}` : `/api/free/browse?q=${encodeURIComponent(q)}&topic=${encodeURIComponent(q ? "" : topic)}&page=${page}`));
    note.textContent = "";
    if (!d) { note.textContent = "The free library isn't answering. Try again in a minute."; return; }
    canAdd = d.can_add;
    if (source === "@librivox") { // audiobooks are listened to on LibriVox's own page
      list.insertAdjacentHTML("beforeend", d.items.map((b) => `<div class="card min-w-0"><p class="font-semibold">${esc(b.title)}</p><p class="text-sm text-slate-400">${esc(b.author || "Unknown")}${b.time ? ` · ${esc(b.time)}` : ""}</p>
        <a href="${esc(b.url)}" target="_blank" rel="noopener" class="btn-secondary mt-2 inline-block py-1 text-sm">Open on LibriVox</a></div>`).join(""));
      if (!list.children.length) note.textContent = "Nothing found: LibriVox searches the start of a title.";
      return;
    }
    list.insertAdjacentHTML("beforeend", d.items.map((b) => `<div class="card flex gap-3" data-title="${esc(b.title)}" data-author="${esc(b.author)}" data-href="${esc(b.href || "")}">
      ${source ? "" : `<img src="/api/free/cover/${b.id}" alt="" loading="lazy" class="h-28 w-20 shrink-0 rounded object-cover bg-slate-800" onerror="this.style.visibility='hidden'">`}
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
    const ok = await attempt(() => (source ? post("/api/free/catalog/add", { id: source, href: card.dataset.href, title: card.dataset.title }) : post("/api/free/add", { title: card.dataset.title, author: card.dataset.author })), "Added to the library; it shows up in a minute");
    btn.textContent = ok ? "Added" : "Add to the library";
    btn.disabled = !!ok;
  };
  mark();
  await loadCats();
  load(false);
  if (canHere("services")) catalogEditor(view.querySelector("#free-admin"), loadCats);
}
