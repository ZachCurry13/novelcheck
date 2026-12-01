// Settings → "Which notices": one switch per kind of phone notice, plus presets (api/noticeprefs.go). The reading summaries
// have their own card below. Notices go to the phones where notifications are on (the card above turns them on).
import { get, put } from "./api.js";
import { attempt, toast, canManage } from "./ui.js";

const KINDS = [
  ["new_books", "New books in the library", "A notice when e-books are added (at most every half hour)"],
  ["new_audio", "New audiobooks", "The same for audiobooks"],
  ["reading", "My book is ready to read", "When a book you started is on its way to your reader"],
  ["answers", "Answers to my requests", "When a parent answers an ask, or a book you wished for arrives"],
  ["kindle", "Kindle app updates", "A reminder when your Kindle app or plugin is out of date"],
  ["events", "Everyday events (parents)", "New wishes, requests, reports and finished jobs", true],
  ["problems", "Problems (parents)", "Something is failing and needs a look", true],
];
const PRESETS = [
  ["all", "Everything", "Every notice", () => true],
  ["calm", "Calm", "Only my books and real problems", (k) => ["reading", "answers", "problems"].includes(k)],
  ["mine", "Just my books", "Only what I asked for", (k) => ["reading", "answers"].includes(k)],
];

export async function renderNoticePrefs(host, user) {
  if (!host) return;
  const prefs = await attempt(() => get("/api/me/notices"));
  if (!prefs) return;
  const rows = KINDS.filter(([, , , parent]) => !parent || canManage(user));
  const matches = (fn) => rows.every(([k]) => prefs[k] === fn(k));
  const draw = () => {
    const now = PRESETS.find(([, , , fn]) => matches(fn));
    host.innerHTML = `<h2 class="text-lg font-semibold">Which notices</h2>
      <p class="text-sm text-slate-400">Pick a starting point, then fine-tune below. This is for you only.</p>
      <div class="flex flex-wrap gap-2">${PRESETS.map(([id, name, note]) => `<button type="button" data-preset="${id}" title="${note}"
        class="${now?.[0] === id ? "btn-primary" : "btn-secondary"} py-1 text-sm">${name}</button>`).join("")}
        ${now ? "" : `<span class="self-center text-xs text-slate-400">Your own mix</span>`}</div>
      <div class="space-y-1">${rows.map(([k, name, note]) => `<label class="toggle min-h-[2.75rem]"><input type="checkbox" data-kind="${k}" ${prefs[k] ? "checked" : ""}>
        <span>${name}<span class="block text-xs text-slate-400">${note}</span></span></label>`).join("")}</div>`;
  };
  const save = async (next) => {
    const saved = await attempt(() => put("/api/me/notices", next));
    if (saved) {
      Object.assign(prefs, saved);
      toast("Saved");
    }
    draw();
  };
  host.onchange = (e) => {
    const box = e.target.closest("[data-kind]");
    if (box) save({ [box.dataset.kind]: box.checked });
  };
  host.onclick = (e) => {
    const p = PRESETS.find(([id]) => id === e.target.closest("[data-preset]")?.dataset.preset);
    if (p) save(Object.fromEntries(rows.map(([k]) => [k, p[3](k)])));
  };
  draw();
}
