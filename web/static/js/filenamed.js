// Books in the library that are listed a second time under a file's name from an e-reader ("Glass Harbor, The", or title and
// author swapped): one list with ticks, joined with one press. On the Nightstand and under Library → Find duplicates.
import { post } from "./api.js";
import { esc, toast } from "./ui.js";

export const isFileNamed = (p) => p.kind === "words" && p.confidence === "likely";

export function renderFileNamed(box, pairs, done) {
  const rows = pairs.map((p) => (p.a.owned ? { book: p.a, again: p.b } : { book: p.b, again: p.a }));
  box.innerHTML = `<div class="card mb-4 space-y-2">
    <p class="text-sm"><b>${rows.length === 1 ? "One entry is a book" : `${rows.length} entries are books`} you already have</b>, listed again under a file's name from an e-reader. Join them and everything (place, rating, shelves, notes) moves onto the library's book. Untick any that is another book: it is kept apart.</p>
    <ul class="max-h-96 divide-y divide-slate-800 overflow-auto text-sm">${rows.map((r, i) => `<li><label class="flex items-start gap-2 py-1.5">
      <input type="checkbox" class="mt-1" data-again="${i}" checked><span class="min-w-0 break-words"><span class="text-slate-400">${esc(r.again.title)}${r.again.author ? ` · ${esc(r.again.author)}` : ""}</span>
      → <b>${esc(r.book.title)}</b>${r.book.author ? ` · ${esc(r.book.author)}` : ""}</span></label></li>`).join("")}</ul>
    <button type="button" class="btn-primary"></button></div>`;
  const btn = box.querySelector("button");
  const ticks = [...box.querySelectorAll("[data-again]")];
  const label = () => {
    const n = ticks.filter((t) => t.checked).length;
    btn.textContent = !n ? "Keep them apart" : n < rows.length ? `Join ${n}, keep ${rows.length - n} apart` : n === 1 ? "Join it" : `Join all ${n}`;
  };
  label();
  box.onchange = label;
  btn.onclick = async () => {
    btn.disabled = true;
    const now = new Map(); // the better rated of two entries lives on, so a book's number can change on the way
    const id = (b) => now.get(b.id) ?? b.id;
    let joined = 0;
    for (const [i, r] of rows.entries()) {
      btn.textContent = `${i + 1} of ${rows.length}…`;
      const a = id(r.again), b = id(r.book);
      try {
        if (!ticks[i].checked) await post("/api/admin/same-books/not", { a, b });
        else {
          const left = (await post("/api/admin/same-books/merge", { a, b, keep: b })).id;
          now.set(r.again.id, left).set(r.book.id, left);
          joined++;
        }
      } catch {
        /* joined or removed elsewhere a moment ago: the list is read again below */
      }
    }
    toast(joined ? `Joined ${joined} book${joined === 1 ? "" : "s"}` : "Okay, kept apart");
    done();
  };
}
