// "Was the spice level right?" about a book that a parent has read: on Home for a month, on the Accuracy page whenever it was, and at
// the end of a book in the web reader (the reader apps ask as well). Yes gives the AI's own level, another number is the parent's.
// The book keeps its level either way.
import { post } from "./api.js";
import { PEPPERS } from "./peppers.js";
import { attempt, esc } from "./ui.js";

const button = (n, cls, text) => `<button type="button" data-give="${n}" class="${cls} py-1" title="${esc(PEPPERS[n].name)}">${text}</button>`;

// b is {id, title, author, level}; no title where the page names the book already.
export const levelAskHTML = (b) => `<div data-ask-level="${b.id}" class="space-y-2 text-sm">
  <p>${b.title ? `<a href="#/library?book=${b.id}" class="font-semibold underline">${esc(b.title)}</a> <span class="text-slate-400">${esc(b.author)}</span><br>` : ""}The AI said level ${b.level}: ${esc(PEPPERS[b.level].name)}.</p>
  <div class="flex flex-wrap gap-2">${button(b.level, "btn-primary", `Yes, ${b.level} is right`)}
    ${PEPPERS.filter((p) => p.n !== b.level).map((p) => button(p.n, "btn-secondary", `<span class="sr-only">No, level </span>${p.n}`)).join("")}
    <button type="button" data-give="skip" class="btn-ghost py-1" title="Don't ask about this book again">Skip</button></div></div>`;

// bindLevelAsk sends the answers to the questions in host and calls then after each.
export function bindLevelAsk(host, then) {
  host.addEventListener("click", async (e) => {
    const b = e.target.closest("[data-give]");
    if (!b) return;
    const skip = b.dataset.give === "skip";
    b.disabled = true;
    if (await attempt(() => post(`/api/books/${b.closest("[data-ask-level]").dataset.askLevel}/disagree`, skip ? { skip } : { level: Number(b.dataset.give) }), skip ? "Skipped" : "Thanks, that is noted")) then();
    b.disabled = false;
  });
}
