// "Confirm book with AI": the server reads the book's first pages, says which book they are of, and what is different here. The
// ticked changes are saved in Calibre; nothing happens before that.
import { post } from "./api.js";
import { esc, attempt, toast } from "./ui.js";
import { dialog, noServer } from "./titlefix.js";

const LABEL = { title: "Title", author: "Author", series: "Series", isbn: "ISBN", description: "Description" };
const short = (t) => (t.length > 200 ? t.slice(0, 200) + "…" : t) || "take it off";

const box = (name, on, html) => `<label class="flex items-start gap-2 rounded-lg bg-slate-800/60 p-2 text-sm">
  <input type="checkbox" ${name} ${on ? "checked" : ""} class="mt-1"><span class="min-w-0 break-words">${html}</span></label>`;
const warn = (html) => `<p class="rounded-lg bg-amber-950/40 p-3 text-sm text-amber-200">${html}</p>`;

function found(b, r) {
  if (!r.title) return `<p class="text-sm">${esc(r.why)}</p>`;
  const name = `<b>${esc(r.title)}</b>${r.author ? ` by <b>${esc(r.author)}</b>` : ""}`;
  return `<p class="text-sm">${r.same ? `It is the right book. Its first pages say ${name}.` : `Its first pages say it is ${name}.`}</p>
    ${r.by ? `<p class="text-xs text-slate-400">Read by ${esc(r.by)}. An AI can misread, so check before you save.</p>` : ""}
    ${r.why ? warn(esc(r.why)) : ""}
    ${r.here ? warn(`Your library has “${esc(r.here)}” already. The two become one book here; Calibre keeps both, and the extra one shows under Duplicates.`) : ""}`;
}

function changes(r) {
  return r.changes.map((c, i) => box(`name="change" value="${i}" ${r.server ? "" : "disabled"}`, r.server && c.tick,
    `<b>${LABEL[c.field]}:</b> ${c.now ? `<s class="text-slate-500">${esc(short(c.now))}</s> → ` : ""}${esc(short(c.to))}${c.number ? ` #${c.number}` : ""}`)).join("");
}

function again(b, r) {
  if (r.here || !r.again && !r.changes.length) return ""; // the library's own book has its look-ups
  return box(`name="again"`, r.again, `Look up its description, genres and rating again
    <span class="block text-xs text-slate-400">${r.foreign ? "The description it has isn't in English. " : ""}A rating by a parent or a Deep Scan stays.${b.approved && !r.same ? " It is still marked OK, from when it had the other name." : ""}</span>`);
}

export async function openConfirm(b, cw, onSaved) {
  const d = dialog("confirm-book-dialog");
  const show = (html) => {
    d.innerHTML = `<form class="max-h-[85vh] space-y-3 overflow-y-auto p-5">
      <div class="flex items-start justify-between gap-3"><h2 class="text-lg font-semibold">Is it really “${esc(b.title)}”?</h2>
        <button type="button" data-close class="btn-ghost px-2 text-xl" aria-label="Close">✕</button></div>${html}</form>`;
  };
  show(`<p class="text-sm" role="status">Reading the book's first pages…</p><p class="text-xs text-slate-400">An AI at home can take a minute or two.</p>`);
  d.onclick = (e) => {
    if (e.target === d || e.target.closest("[data-close]")) d.close();
  };
  d.showModal();
  let r;
  do r = await attempt(() => post(`/api/books/${b.id}/confirm`));
  while (r?.reading && d.open);
  if (!r || !d.open) return d.close();
  const more = again(b, r);
  show(`${found(b, r)}${changes(r)}${r.changes.length && !r.server ? noServer(cw) : ""}${more}
    ${more || r.changes.length && r.server ? `<button class="btn-primary">Fix it</button>` : ""}`);
  d.querySelector("form").onsubmit = async (e) => {
    e.preventDefault();
    const form = e.target;
    const body = { calibre_id: r.calibre_id, changes: [...form.querySelectorAll("[name=change]:checked")].map((c) => r.changes[c.value]), again: !!form.again?.checked };
    if (!body.changes.length && !body.again) return toast("Tick what to fix", true);
    const btn = form.querySelector(".btn-primary");
    btn.disabled = true;
    btn.textContent = "Saving…";
    const saved = await attempt(() => post(`/api/books/${b.id}/confirm/save`, body));
    btn.disabled = false;
    btn.textContent = "Fix it";
    if (!saved) return;
    toast(saved.apart ? "Saved in Calibre. Another copy keeps the old name, so this one gets its own page in a minute." : body.changes.length ? "Fixed in Calibre and here" : "Looking it up again");
    d.close();
    onSaved(saved.book.id);
  };
}
