// Reading challenges (Stats → Challenges): the list, and making a new one, a board of squares (typed, or read off a
// photo by the local AI) or a family goal (books or hours by a day). One board opens in js/challengeboard.js.
import { get, post } from "./api.js";
import { statsTabsHTML } from "./statstabs.js";
import { esc, attempt, toast } from "./ui.js";
import { shrinkPhoto } from "./photo.js";
import { setBars } from "./progress.js";

const yearAhead = () => (new Date().getMonth() === 11 ? new Date().getFullYear() + 1 : new Date().getFullYear());

function cardHTML(row) {
  const c = row.challenge;
  if (c.kind === "goal") {
    const total = row.family.reduce((n, p) => n + p.amount, 0);
    const shown = c.unit === "hours" ? total.toFixed(1) : total;
    return `<a href="#/challenge?id=${c.id}" class="card block space-y-1 p-3"><b>${esc(c.name)}</b>
      <span class="block text-sm text-slate-400">${shown} of ${c.goal} ${c.unit} together · until ${esc(c.ends)}</span>
      <span class="block h-2 overflow-hidden rounded-full bg-slate-800"><span class="block h-2 bg-indigo-400" data-pct="${Math.min(100, (100 * total) / c.goal).toFixed(1)}"></span></span></a>`;
  }
  return `<a href="#/challenge?id=${c.id}" class="card block space-y-1 p-3"><b>${esc(c.name)}</b>
    <span class="block text-sm text-slate-400">Your board: ${row.filled} of ${row.squares} squares · ${esc(c.starts)} to ${esc(c.ends)}</span>
    <span class="block h-2 overflow-hidden rounded-full bg-slate-800"><span class="block h-2 bg-indigo-400" data-pct="${((100 * row.filled) / Math.max(1, row.squares)).toFixed(1)}"></span></span></a>`;
}

const formHTML = () => {
  const y = yearAhead();
  return `<form id="ch-new" class="card space-y-2 p-3"><b>New challenge</b>
    <label class="block text-sm">Name<input name="name" class="input mt-1" maxlength="120" required value="${y} reading challenge"></label>
    <label class="block text-sm">Kind<select name="kind" class="input mt-1"><option value="board">A board of squares (each person fills their own)</option><option value="goal">A family goal (a number of books or hours together)</option></select></label>
    <div class="grid grid-cols-2 gap-2"><label class="block text-sm">First day<input name="starts" type="date" class="input mt-1" value="${y}-01-01" required></label>
      <label class="block text-sm">Last day<input name="ends" type="date" class="input mt-1" value="${y}-12-31" required></label></div>
    <div data-board class="space-y-2"><label class="block text-sm">Squares, one per line<textarea name="squares" rows="8" class="input mt-1" placeholder="A book with a map&#10;A book that is part of a series&#10;A book with a pink cover"></textarea></label>
      <label class="btn-secondary inline-flex cursor-pointer">📷 Read squares from a photo<input type="file" accept="image/*" class="hidden" data-photo></label>
      <p class="text-xs text-slate-400">The photo is read by your own AI on the NovelCheck computer and isn't kept. Check the squares it found before you save.</p></div>
    <label data-board-only class="flex items-start gap-2 text-sm"><input type="checkbox" name="verified" checked class="mt-1"> <span>Story squares take only books NovelCheck has read in full, each with a passage from the book as proof (fewer books, but sure ones). Squares like "part of a series" use what NovelCheck knows either way.</span></label>
    <div data-goal class="hidden grid grid-cols-2 gap-2"><label class="block text-sm">Goal<input name="goal" type="number" min="1" class="input mt-1" value="30"></label>
      <label class="block text-sm">Of<select name="unit" class="input mt-1"><option value="books">books</option><option value="hours">hours</option></select></label></div>
    <button class="btn-primary">Start it</button></form>`;
};

export async function renderChallenges(view) {
  view.innerHTML = `${statsTabsHTML("challenges")}<h1 class="mb-1 page-title">Reading challenges</h1>
    <p class="mb-4 text-sm text-slate-400">Boards of squares like "a book with a map" that each of you fills with books, and family goals. NovelCheck suggests books for a square from what it knows about them: series, pages, genres, the cover's colors and what it found reading the book.</p>
    <div id="ch-list" class="mb-4 space-y-2"><p class="text-slate-400">Loading…</p></div>${formHTML()}`;
  const list = view.querySelector("#ch-list"), form = view.querySelector("#ch-new");
  const load = async () => {
    const data = await get("/api/challenges").catch(() => null);
    if (!view.isConnected) return;
    list.innerHTML = !data ? `<p class="text-slate-400">Couldn't load the challenges just now.</p>`
      : data.challenges.length ? data.challenges.map(cardHTML).join("") : `<p class="text-sm text-slate-400">No challenges yet. Start one below.</p>`;
    setBars(list);
  };
  form.kind.addEventListener("change", () => {
    form.querySelector("[data-board]").classList.toggle("hidden", form.kind.value !== "board");
    form.querySelector("[data-goal]").classList.toggle("hidden", form.kind.value !== "goal");
    form.querySelector("[data-board-only]").classList.toggle("hidden", form.kind.value !== "board");
  });
  form.querySelector("[data-photo]").addEventListener("change", async (e) => {
    const file = e.target.files?.[0];
    if (!file) return;
    toast("Reading the board… a local AI can take a minute");
    const image = await shrinkPhoto(file).catch(() => null);
    const r = image && (await attempt(() => post("/api/challenges/read-photo", { image })));
    if (r?.squares) {
      form.squares.value = r.squares.join("\n");
      toast(`Found ${r.squares.length} squares. Check them, then Start it.`);
    }
    e.target.value = "";
  });
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const body = { name: form.name.value, kind: form.kind.value, starts: form.starts.value, ends: form.ends.value,
      squares: form.squares.value.split("\n"), goal: Number(form.goal.value), unit: form.unit.value, verified: form.verified.checked };
    const r = await attempt(() => post("/api/challenges", body), "Challenge started");
    if (r?.id) location.hash = `#/challenge?id=${r.id}`;
  });
  await load();
}
