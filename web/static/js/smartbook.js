// The smart library on a book's page: how long it will take you, its reading level, what it's about (measured over
// the whole book), a recap and who's who only as far as you've read, the one before in the series, and questions to
// talk about. Heavy scenes are shown by place only.
import { get, post } from "./api.js";
import { esc, attempt } from "./ui.js";
import { setBars } from "./progress.js";

const hours = (m) => (m >= 90 ? `${Math.round(m / 6) / 10} hours` : `${Math.max(1, m)} minutes`);
const grade = (g) => (g < 1 ? "" : g >= 12.5 ? "adult" : `about grade ${Math.round(g)}`);
const pct = (f) => `${Math.round(f * 100)}%`;
const fold = (title, body) => `<details class="mt-2"><summary class="cursor-pointer font-semibold">${title}</summary><div class="mt-1 text-sm">${body}</div></details>`;
export const headsUpOn = () => { try { return localStorage.getItem("nc-headsup") !== "off"; } catch { return true; } };

const recapHTML = (list) => list.map((p) => `<p class="mb-1">${esc(p.text)}</p>`).join("");
const peopleHTML = (list) => `<ul>${list.map((p) => `<li><b>${esc(p.name)}</b>${p.who ? ` <span class="text-slate-400">${esc(p.who)}</span>` : ""}</li>`).join("")}</ul>`;

function html(d, openOne) {
  if (!d.words && !d.read) return "";
  const line = [d.minutes != null && `⏱ ${d.place > 0.01 ? `${hours(d.minutes)} left for you` : `about ${hours(d.minutes)} for you`}`,
    d.words && `${Math.round(d.words / 1000)}k words`, grade(d.grade) && `reading level: ${grade(d.grade)}`].filter(Boolean).join(" · ");
  let out = `<section class="card mt-3 p-3"><h3 class="font-semibold">Smart library</h3>${line ? `<p class="text-sm text-slate-400">${line}</p>` : ""}`;
  if (!d.read) return `${out}<p class="mt-1 text-xs text-slate-400">NovelCheck hasn't read this one for the smart library yet.</p></section>`;
  if (d.themes.length) out += `<p class="mt-2 flex flex-wrap gap-1">${d.themes.map((t) => `<a href="#/smart?theme=${t.key}" class="chip-none" title="Part of ${pct(t.share)} of the book">${esc(t.label)}${t.level === "some" ? " (some)" : ""}</a>`).join("")}</p>`;
  const to = d.place > 0.01 ? `(to your place, ${pct(d.place)})` : "";
  if (d.recap.length) out += fold(`Catch me up ${to}`, recapHTML(d.recap));
  if (d.people.length) out += fold(`Who's who ${to}`, peopleHTML(d.people));
  if (!d.recap.length) out += `<p class="mt-2 text-sm text-slate-400">Catch me up and Who's who fill in as you read, so nothing is spoiled.</p>`;
  out += `<button type="button" data-all class="btn-ghost mt-1 py-1 text-xs">I've finished it: show the whole recap</button>`;
  if (d.previous && openOne) out += `<details class="mt-2" data-prev="${d.previous.id}"><summary class="cursor-pointer font-semibold">Previously: ${esc(d.previous.title)}</summary><div class="mt-1 text-sm">Loading…</div></details>`;
  const checked = d.checked_to <= 0 ? "Not checked for heavy scenes yet. Books on a Nightstand go first, the others when the whole library has been read."
    : `${d.heavy.length ? "" : "No heavy scenes found. "}${d.checked_to < 1 ? `Checked up to ${pct(d.checked_to)} so far.` : "The AI can miss one."}`;
  if (!d.heavy.length) out += `<p class="mt-2 text-sm text-slate-400"><b>Heads-up:</b> ${checked}</p>`;
  else {
    out += fold("Heads-up: where the heavy parts are", `<ul>${d.heavy.map((h) => `<li>${pct(h.from)}–${pct(h.to)}: ${esc(h.what.join(", "))}</li>`).join("")}</ul>
      <p class="mt-1 text-slate-400">${checked}</p>
      <label class="mt-1 flex items-center gap-2"><input type="checkbox" data-headsup ${headsUpOn() ? "checked" : ""}> Warn me in NovelCheck's reader before one</label>`);
  }
  out += `<button type="button" data-questions class="btn-secondary mt-2 py-1 text-sm">Questions to talk about</button><ol class="mt-1 list-decimal pl-5 text-sm" data-qlist></ol>`;
  return `${out}</section>`;
}

export async function mountSmart(host, bookId) {
  const d = await get(`/api/books/${bookId}/smart`).catch(() => null);
  if (!d || !host.isConnected) return;
  host.innerHTML = html(d, true);
  setBars(host);
  host.querySelector("[data-all]")?.addEventListener("click", async (e) => {
    if (!confirm("Show the whole recap, including the ending?")) return;
    const all = await attempt(() => get(`/api/books/${bookId}/smart?at=1`));
    if (all) e.target.outerHTML = fold("The whole book", recapHTML(all.recap) + peopleHTML(all.people));
  });
  const prev = host.querySelector("[data-prev]");
  prev?.addEventListener("toggle", async () => {
    if (!prev.open || prev.dataset.done) return;
    prev.dataset.done = "1";
    const p = await get(`/api/books/${prev.dataset.prev}/smart?at=1`).catch(() => null);
    prev.lastElementChild.innerHTML = p ? recapHTML(p.recap) : "Couldn't load it.";
  });
  host.querySelector("[data-headsup]")?.addEventListener("change", (e) => {
    try { localStorage.setItem("nc-headsup", e.target.checked ? "on" : "off"); } catch { /* private window */ }
  });
  host.querySelector("[data-questions]")?.addEventListener("click", async (e) => {
    e.target.disabled = true;
    const r = await attempt(() => post(`/api/books/${bookId}/questions`));
    e.target.disabled = false;
    if (r) host.querySelector("[data-qlist]").innerHTML = r.questions.map((q) => `<li>${esc(q)}</li>`).join("");
  });
}
