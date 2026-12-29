// Admin → Library → "Kindle tasks": ask a Kindle (in NovelCheck, from anywhere) to do something at its next sync:
// back up, tidy its books, delete crash logs, delete books NovelCheck holds a copy of, move books into a folder, or
// download library books. The plugin (js-free, plugin 1.59) asks for the waiting tasks, does them and reports back
// (api/kindletasks_handlers.go). Only these tasks exist, and the Kindle app and the Xteink app know a few of them.
import { get, post, del } from "./api.js";
import { esc, attempt } from "./ui.js";

const KIND = { backup: "Back up", tidy: "Tidy the books", crashlogs: "Delete crash logs", delete_books: "Delete books", download_books: "Send books", move_books: "Move books",
  report: "Report its books", highlights: "Send highlights", stats: "Sync reading statistics", download_nightstand: "Download the Nightstand", tidy_names: "Tidy book names",
  selftest: "Self-test and send the log", update_plugin: "Update the plugin", stop: "Stop what it's doing", resume_auto: "Resume the automatic jobs", set_auto: "Automatic switch", set_home: "Home address", remove_store: "Remove store books" };
// the plugin's automatic switches (More > Settings > Automatic jobs on the Kindle)
const SWITCH = { auto_report: "Report books", auto_download: "Download Nightstand", auto_stats: "Reading stats",
  auto_highlights: "Highlights", auto_finish: "Ask for stars at the end", auto_backup: "Daily backup (on the charger)",
  auto_crashlogs: "Delete crash logs", auto_update: "Install updates" };
const BUTTONS = { plugin: ["backup", "tidy", "crashlogs", "report", "highlights", "stats", "download_nightstand", "tidy_names", "selftest", "update_plugin", "stop", "resume_auto"],
  app: ["backup", "crashlogs", "download_nightstand", "selftest"], xteink: ["backup", "report", "download_nightstand", "selftest"] };
const mb = (b) => (b >= 1e6 ? `${(b / 1e6).toFixed(1)} MB` : `${Math.max(1, Math.round(b / 1e3))} KB`);

// user: whose Kindles ("" = your own; a parent can pick a kid's or, as the main admin, anyone's, from people).
export async function renderKindleTasks(host, device = "", user = "", people = []) {
  host.textContent = "Loading…";
  const who = user ? `user=${encodeURIComponent(user)}` : "";
  const qs = (extra) => [who, extra].filter(Boolean).join("&");
  const r = await get(`/api/me/kindle-tasks?${qs(device ? `device=${encodeURIComponent(device)}` : "")}`).catch(() => null);
  const pick = Array.isArray(people) && people.length > 1 ? `<label class="mb-2 block text-xs text-slate-400">Whose Kindle <select id="kt-user" class="input mt-1"><option value="">Mine</option>
    ${people.map((p) => `<option value="${p.id}" ${String(p.id) === String(user) ? "selected" : ""}>${esc(p.username)}</option>`).join("")}</select></label>` : "";
  const bindUser = () => { const s = host.querySelector("#kt-user"); if (s) s.onchange = () => renderKindleTasks(host, "", s.value, people); };
  if (!r) { host.innerHTML = `${pick}<p>Couldn't load that just now.</p>`; bindUser(); return; }
  if (!r.devices.length) { host.innerHTML = `${pick}<p>No e-reader yet. Open NovelCheck on it and tap Sync now (in KOReader and on an Xteink it is under More).</p>`; bindUser(); return; }
  const dev = r.device;
  const task = (t) => `<li class="flex items-center justify-between gap-2 py-1"><span class="min-w-0"><b>${esc(KIND[t.kind] || t.kind)}</b> <span class="text-slate-400">${esc(t.device || "any Kindle")}</span>
    ${t.note ? `<span class="block text-xs text-slate-400">${esc(t.note)}</span>` : ""}</span>
    ${t.status === "waiting" ? `<button type="button" data-kt-cancel="${t.id}" class="btn-ghost shrink-0 py-0.5 text-xs">Take back</button>` : `<span class="shrink-0 text-xs ${t.status === "done" ? "text-emerald-400" : "text-slate-400"}">${esc(t.status)}</span>`}</li>`;
  const plugin = r.kind === "plugin"; // the KOReader plugin's Kindle (the Kindle app can't tidy or delete files)
  const xteink = r.kind === "xteink"; // its app reports, downloads, backs up, and deletes only what came from NovelCheck
  const it = xteink ? "reader" : "Kindle";
  const state = (f) => (xteink ? (f.removable ? "in NovelCheck ✓" : "not from NovelCheck") : f.store ? "Amazon store" : f.backed_up ? "backed up ✓" : "not backed up");
  const file = (f) => `<li class="flex items-center gap-2 py-1">${xteink && !f.removable ? "" : `<input type="checkbox" data-kt-file="${esc(f.filename)}" aria-label="${esc(f.title || f.filename)}">`}
      <span class="min-w-0 flex-1"><span class="block break-words">${esc(f.title || f.filename)}${f.author ? ` <span class="text-slate-400">· ${esc(f.author)}</span>` : ""}</span>
      <span class="block break-words text-xs text-slate-500">${esc(f.filename)}${f.size ? ` · ${mb(f.size)}` : ""}</span></span>
      <span class="shrink-0 text-xs ${f.backed_up || f.store || f.removable ? "text-emerald-400" : xteink ? "text-slate-400" : "text-amber-400"}">${state(f)}</span></li>`;
  host.innerHTML = `${pick}${plugin ? `<p class="mb-2"><button type="button" data-kt-clean class="btn-primary">Clean up this Kindle</button>
      <span class="block text-xs text-slate-400">Moves its books into KOReader's library folder (Books/NovelCheck) and deletes the extra copies of the same book, keeping the one read furthest${(r.duplicates || []).length ? ` (${r.duplicates.length} book${r.duplicates.length === 1 ? "" : "s"} with extra copies)` : ""}.</span></p>` : ""}<p class="mb-2">${xteink ? "It does these the next time NovelCheck is open on it." : "The Kindle does these at its next sync. Only backed-up books can be deleted; Amazon store books can be removed, since they stay in the Amazon cloud."}</p>
    <label class="mb-2 block text-xs text-slate-400">E-reader <select id="kt-dev" class="input mt-1">${r.devices.map((d) => `<option ${d.name === dev ? "selected" : ""}>${esc(d.name)}</option>`).join("")}</select></label>
    <p class="mb-2 flex flex-wrap gap-2">${BUTTONS[r.kind].map((k) => `<button type="button" data-kt="${k}" class="btn-secondary py-1 text-sm">${esc(k === "tidy" ? "Tidy its books into Books/NovelCheck" : KIND[k])}</button>`).join("")}</p>
    ${xteink ? "" : `<details class="mb-3"><summary class="cursor-pointer text-sm text-slate-300">Its automatic switches</summary>
      <ul class="mt-1 divide-y divide-slate-800 text-sm">${Object.entries(SWITCH).map(([k, l]) => `<li class="flex items-center justify-between gap-2 py-1"><span class="min-w-0">${esc(l)}</span>
        <span class="flex shrink-0 gap-1"><button type="button" data-kt-sw="${k}" data-on="1" class="btn-ghost py-0.5 text-xs">Turn on</button><button type="button" data-kt-sw="${k}" data-on="0" class="btn-ghost py-0.5 text-xs">Turn off</button></span></li>`).join("")}</ul>
      <p class="mt-1 text-xs text-slate-500">Changes apply at the next sync. A plugin update needs a KOReader restart.</p></details>
    ${(r.duplicates || []).length ? `<h4 class="label">The same book more than once (${r.duplicates.length})</h4>
      <p class="mb-1 text-xs text-slate-400">★ is the copy you read furthest; it stays. The others are deleted at the next sync.</p>
      <ul class="mb-3 divide-y divide-slate-800 text-sm">${r.duplicates.map((g, gi) => `<li class="py-1.5"><b>${esc(g[0].title || g[0].filename)}</b>
        <ul class="mt-1 space-y-0.5 text-xs text-slate-400">${g.map((f, i) => `<li>${i === 0 ? "★ " : ""}${esc(f.filename)} · ${mb(f.size)} · ${Math.round((f.percent || 0) * 100)}% read${f.backed_up ? "" : " · not backed up"}</li>`).join("")}</ul>
        <button type="button" data-kt-keep="${gi}" class="btn-ghost mt-1 py-0.5 text-xs">Keep the ★ copy, delete the others</button></li>`).join("")}</ul>` : ""}`}
    <h4 class="label">Books on this ${it} (${r.files.length})</h4>
    ${xteink ? `<p class="mb-1 text-xs text-slate-400">Books that came from NovelCheck can be deleted from here; they stay in your library. Any other is deleted on the reader itself.</p>` : ""}
    <ul class="max-h-80 divide-y divide-slate-800 overflow-auto pr-2 text-sm">${r.files.map(file).join("") || `<li class="py-2 text-slate-500">No books reported yet.</li>`}</ul>
    <p class="mt-2 flex flex-wrap items-center gap-2">${r.kind === "app" ? `<button type="button" data-kt="remove_store" class="btn-secondary py-1 text-sm">Remove the ticked store books (they stay in the Amazon cloud)</button>` : ""}<button type="button" data-kt="delete_books" class="btn-secondary py-1 text-sm">Delete the ticked books from the ${it}</button>
      ${xteink ? "" : `<input id="kt-folder" class="input w-44" placeholder="folder under Books" maxlength="60"><button type="button" data-kt="move_books" class="btn-secondary py-1 text-sm">Move the ticked books there</button>`}</p>
    <h4 class="label mt-4">Send library books to this ${it}</h4>
    <p class="flex gap-2"><input id="kt-q" class="input flex-1" placeholder="Search title or author"><button type="button" id="kt-search" class="btn-secondary py-1 text-sm">Search</button></p>
    <ul id="kt-hits" class="mt-1 divide-y divide-slate-800 text-sm"></ul>
    <h4 class="label mt-4">Tasks</h4>
    <ul class="divide-y divide-slate-800 text-sm">${r.tasks.map(task).join("") || `<li class="py-1 text-slate-500">None yet.</li>`}</ul>`;
  const again = () => renderKindleTasks(host, host.querySelector("#kt-dev")?.value || dev, user, people);
  const make = async (kind, extra = {}, msg = `Queued: it happens at the ${it}'s next sync`) => {
    const res = await attempt(() => post(`/api/me/kindle-tasks?${qs("")}`, { device: host.querySelector("#kt-dev").value, kind, ...extra }), msg);
    if (res) again();
  };
  host.querySelector("#kt-dev").onchange = again;
  bindUser();
  host.onclick = async (e) => {
    if (e.target.closest("[data-kt-clean]")) {
      const groups = r.duplicates || [];
      if (!confirm(`Clean up this Kindle? Its books move into Books/NovelCheck${groups.length ? ` and ${groups.reduce((n, g) => n + g.length - 1, 0)} extra copies are deleted (the copy read furthest stays)` : ""}. It happens at its next sync.`)) return;
      const device = host.querySelector("#kt-dev").value, url = `/api/me/kindle-tasks?${qs("")}`;
      const ok = await attempt(async () => {
        await post(url, { device, kind: "tidy" });
        for (const g of groups) await post(url, { device, kind: "delete_books", filenames: g.slice(1).map((f) => f.filename), keep: g[0].filename });
        return true;
      }, "Queued: the Kindle cleans up at its next sync");
      if (ok) again();
      return;
    }
    const keep = e.target.closest("[data-kt-keep]");
    if (keep) {
      const g = r.duplicates[Number(keep.dataset.ktKeep)];
      const others = g.slice(1).map((f) => f.filename);
      if (confirm(`Keep "${g[0].filename}" and delete ${others.length} other cop${others.length === 1 ? "y" : "ies"}?`)) make("delete_books", { filenames: others, keep: g[0].filename });
      return;
    }
    const sw = e.target.closest("[data-kt-sw]");
    if (sw) return make("set_auto", { switch: sw.dataset.ktSw, on: sw.dataset.on === "1" }, `Queued: ${SWITCH[sw.dataset.ktSw]} ${sw.dataset.on === "1" ? "on" : "off"} at the next check-in`);
    const k = e.target.closest("[data-kt]")?.dataset.kt, c = e.target.closest("[data-kt-cancel]")?.dataset.ktCancel, s = e.target.closest("#kt-search"), q = e.target.closest("[data-kt-send]")?.dataset.ktSend;
    const ticked = () => [...host.querySelectorAll("[data-kt-file]:checked")].map((x) => x.dataset.ktFile);
    if (c) { await attempt(() => del(`/api/me/kindle-tasks/${c}?${qs("")}`), "Taken back"); again(); }
    else if (q) make("download_books", { book_ids: [Number(q)] });
    else if (s) {
      const list = await get(`/api/books?q=${encodeURIComponent(host.querySelector("#kt-q").value)}&limit=8`).catch(() => null);
      const books = Array.isArray(list) ? list : list?.books || [];
      host.querySelector("#kt-hits").innerHTML = books.map((b) => `<li class="flex items-center justify-between gap-2 py-1"><span class="min-w-0 break-words">${esc(b.title)} <span class="text-slate-400">· ${esc(b.author || "")}</span></span>
        <button type="button" data-kt-send="${b.id}" class="btn-ghost shrink-0 py-0.5 text-xs">Send</button></li>`).join("") || `<li class="py-1 text-slate-500">Nothing found.</li>`;
    } else if (k && !["delete_books", "move_books", "remove_store"].includes(k)) make(k);
    else if (k === "remove_store") { const f = ticked(); if (f.length && confirm(`Remove ${f.length} book(s) from the Kindle? They stay in the Amazon library and can be downloaded again there.`)) make(k, { filenames: f }); }
    else if (k === "delete_books") { const f = ticked(); if (f.length && confirm(`Delete ${f.length} book(s) from the ${it}? ${xteink ? "They stay in NovelCheck." : "NovelCheck keeps a backup."}`)) make(k, { filenames: f }); }
    else if (k === "move_books") { const f = ticked(); if (f.length) make(k, { filenames: f, folder: host.querySelector("#kt-folder").value }); }
  };
}
