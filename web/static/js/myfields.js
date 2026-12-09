// The book window's "My fields": a person's own fields on this book ("Gift from", "Bought", "Lent to"), private to them.
// Each value links to the Library showing every book of theirs with the same value.
import { get, post, put, del } from "./api.js";
import { $, esc, attempt, toast } from "./ui.js";

const KINDS = [["text", "Text"], ["date", "Date (2026-12-25)"], ["number", "Number"], ["yesno", "Yes or no"]];

const input = (f) => f.kind === "yesno"
  ? `<select class="input w-auto py-1 text-sm" data-fv="${f.id}"><option value="">–</option><option value="yes"${f.value === "yes" ? " selected" : ""}>Yes</option><option value="no"${f.value === "no" ? " selected" : ""}>No</option></select>`
  : `<input class="input py-1 text-sm" data-fv="${f.id}" value="${esc(f.value)}" maxlength="200" ${f.kind === "number" ? 'inputmode="decimal"' : ""} ${f.kind === "date" ? 'placeholder="2026-12-25"' : ""}>`;

const row = (f) => `<div class="flex items-center gap-2" data-field="${f.id}"><label class="w-28 shrink-0 truncate text-sm text-slate-400" title="${esc(f.name)}">${esc(f.name)}</label>${input(f)}
  ${f.value ? `<a class="text-xs underline" href="#/library?field=${f.id}&field_value=${encodeURIComponent(f.value)}" data-close>Same</a>` : ""}
  <button type="button" class="text-xs text-slate-500 underline" data-fdel="${f.id}" title="Delete this field from all your books">Delete</button></div>`;

export const myFieldsHTML = () => `<section id="my-fields" class="space-y-2"><span class="label">My fields</span><div data-fields class="space-y-2"></div>
  <form data-fadd class="flex flex-wrap items-center gap-2"><input name="name" class="input w-40 py-1 text-sm" placeholder="New field, like Lent to" maxlength="40" required>
  <select name="kind" class="input w-auto py-1 text-sm">${KINDS.map(([k, l]) => `<option value="${k}">${l}</option>`).join("")}</select><button class="btn-secondary py-1 text-sm">Add field</button></form></section>`;

export async function bindMyFields(dlg, bookId) {
  const host = $("#my-fields", dlg);
  if (!host) return;
  const paint = async () => {
    const list = (await attempt(() => get(`/api/books/${bookId}/fields`))) || [];
    $("[data-fields]", host).innerHTML = list.length ? list.map(row).join("") : `<p class="text-sm text-slate-500">None yet. Add one below; it is private to you and shows on every book.</p>`;
  };
  host.addEventListener("change", async (e) => {
    const el = e.target.closest("[data-fv]");
    if (!el) return;
    const r = await attempt(() => put(`/api/books/${bookId}/fields/${el.dataset.fv}`, { value: el.value }));
    if (r) paint();
  });
  host.addEventListener("click", async (e) => {
    const d = e.target.closest("[data-fdel]");
    if (!d || !confirm("Delete this field and its values on every book?")) return;
    if (await attempt(() => del(`/api/me/fields/${d.dataset.fdel}`))) paint();
  });
  $("[data-fadd]", host).addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const r = await attempt(() => post("/api/me/fields", { name: fd.get("name"), kind: fd.get("kind") }));
    if (r) { e.target.reset(); toast("Field added"); paint(); }
  });
  paint();
}
