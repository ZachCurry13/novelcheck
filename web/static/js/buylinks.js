// "Buy it": links to legitimate shops for a book the family doesn't have, shown under the Libby answer in the book
// window. Nothing is sent anywhere until a link is tapped; then only the title and author go to that shop's search.
import { esc } from "./ui.js";

const shops = (q, audio) => [
  ["Bookshop.org (paper, supports local shops)", `https://bookshop.org/search?keywords=${q}`],
  ["Kobo (e-book)", `https://www.kobo.com/us/en/search?query=${q}`],
  ...(audio ? [["Libro.fm (audiobook, supports local shops)", `https://libro.fm/search?q=${q}`]] : []),
];

export function buyLinksHTML(b, wantAudio) {
  const q = encodeURIComponent([b.title, b.author].filter(Boolean).join(" "));
  return `<div class="rounded-lg bg-slate-800/60 p-3 text-sm"><p class="label">Buy it</p><ul class="space-y-1">${shops(q, wantAudio)
    .map(([name, url]) => `<li><a href="${esc(url)}" target="_blank" rel="noopener noreferrer" class="underline">${esc(name)} ↗</a></li>`).join("")}</ul></div>`;
}
