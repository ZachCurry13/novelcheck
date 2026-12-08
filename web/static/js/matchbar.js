// The tag under a Library cover: the read book's strongest theme.
const ICON = { christmas: "🎄 ", halloween: "🎃 " };
export const themeTag = (b) => (b.theme ? `<div class="mt-1"><span class="chip bg-slate-800 text-slate-300">${ICON[b.theme.key] || ""}${esc(b.theme.label)} ${b.theme.percent}%</span></div>` : "");

// How well a book matches the collection's theme, under its card: a percent and a bar, and why when it is low.
import { esc } from "./ui.js";

export const matchBar = (b) => (b.match === undefined || b.match === null ? "" : `<div class="mt-1 text-xs text-slate-400">
  <span class="flex justify-between gap-2"><span>${esc(b.set_note || "Match")}</span><b>${b.match}%</b></span>
  <span class="mt-0.5 block h-1 rounded bg-slate-800"><span class="block h-1 rounded bg-indigo-500" data-pct="${b.match}"></span></span></div>`);
