// A quiet warning in NovelCheck's reader shortly before a heavy part (from the smart library), once per part, unless
// switched off on the book's page.
import { headsUpOn } from "./smartbook.js";

export async function headsUp(bookId, say) {
  const d = await fetch(`/api/books/${bookId}/smart?at=0`, { credentials: "same-origin" }).then((r) => (r.ok ? r.json() : null)).catch(() => null);
  const told = new Set();
  return (fraction) => {
    if (!d || !headsUpOn()) return;
    const next = d.heavy.find((h, i) => !told.has(i) && h.from > fraction && h.from - fraction < 0.015);
    if (!next) return;
    told.add(d.heavy.indexOf(next));
    say(`Heads-up: ${next.what.join(", ")} coming soon.`);
  };
}
