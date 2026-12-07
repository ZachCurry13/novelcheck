// One reading challenge: a board (your squares; tap one for the books that fit it) or a family goal (everyone's
// part). The AI's search for a story square ("a book with a map") is the collections' AI, run by a parent; what it
// finds is saved on the square for the whole family.
import { get, post, put, del } from "./api.js";
import { esc, attempt, toast } from "./ui.js";
import { setBars } from "./progress.js";

const bookRow = (b, act) => `<li class="flex items-center justify-between gap-2 border-t border-slate-700 py-2">
  <span class="min-w-0"><a href="#/library?book=${b.id}" class="font-semibold">${esc(b.title)}</a>${b.author ? ` <span class="text-sm text-slate-400">· ${esc(b.author)}</span>` : ""}
  ${b.why ? `<span class="block text-xs text-slate-400">${esc(b.why)}</span>` : ""}</span>${act}</li>`;

async function squarePanel(box, c, pos, refresh) {
  box.innerHTML = `<p class="text-slate-400">Loading…</p>`;
  const d = await get(`/api/challenges/${c.id}/squares/${pos}`).catch(() => null);
  if (!d) return (box.innerHTML = `<p class="text-slate-400">Couldn't load this square.</p>`);
  const rules = c.rules.map((r) => `<option value="${esc(r.Key)}" ${r.Key === d.square.rule ? "selected" : ""}>${esc(r.Label)}</option>`).join("");
  const use = (b) => `<button type="button" data-use="${b.id}" class="btn-primary py-1 text-sm">Use</button>`;
  const meaning = d.square.meaning ? `<p class="text-sm">${esc(d.square.meaning)}</p>` : `<p class="text-sm text-slate-400">What counts is being written by the AI; it shows here soon.</p>`;
  box.innerHTML = `<div class="card space-y-2 p-3"><b class="text-lg">${esc(d.square.prompt)}</b>${meaning}
    ${d.may_change ? `<details><summary class="cursor-pointer text-xs text-slate-400">Change what counts</summary><textarea data-meaning rows="2" maxlength="300" class="input mt-1">${esc(d.square.meaning || "")}</textarea><button type="button" data-save-meaning class="btn-secondary mt-1 py-1 text-sm">Save</button></details>` : ""}
    ${d.may_change ? `<label class="block text-sm text-slate-400">How books are matched<select data-rule class="input mt-1">${rules}</select></label>`
      : `<p class="text-sm text-slate-400">Matched by: ${esc(d.rule_label)}</p>`}
    <h3 class="font-semibold">${d.square.rule === "pick" || d.square.rule === "theme" ? "Books you finished" : "Books you finished that fit"}</h3>
    ${d.finished.length ? `<ul>${d.finished.map((b) => bookRow(b, use(b))).join("")}</ul>` : `<p class="text-sm text-slate-400">${d.square.rule === "pick" ? "None finished in the challenge's days yet." : "None yet, as far as NovelCheck can tell."}</p>`}
    <h3 class="font-semibold">In the library</h3>
    ${d.library.length ? `<ul>${d.library.map((b) => bookRow(b, "")).join("")}</ul>` : `<p class="text-sm text-slate-400">${d.square.rule === "pick" ? "This one is yours to choose: pick any book you finished." : d.square.rule === "theme" ? "The AI hasn't searched for this square yet." : "No match among the newest library books."}</p>`}
    ${d.may_search ? `<button type="button" data-search class="btn-secondary">🔎 ${d.verified ? "Search the books NovelCheck read" : "Let the AI look for books"}</button>` : ""}
    ${d.verified && d.square.rule === "theme" ? `<p class="text-xs text-slate-400">Only books NovelCheck read in full count here, each with a passage from the book as proof. The AI can still misjudge a passage: read the proof.</p>` : ""}
    <button type="button" data-clear class="btn-ghost">Empty this square</button></div>`;
  box.onclick = async (e) => {
    const t = e.target;
    if (t.dataset.use) {
      await attempt(() => put(`/api/challenges/${c.id}/marks/${pos}`, { book_id: Number(t.dataset.use) }), "Square filled");
      refresh();
    } else if (t.matches("[data-save-meaning]")) {
      await attempt(() => put(`/api/challenges/${c.id}/squares/${pos}`, { meaning: box.querySelector("[data-meaning]").value }), "Saved");
      squarePanel(box, c, pos, refresh);
    } else if (t.matches("[data-clear]")) {
      await attempt(() => put(`/api/challenges/${c.id}/marks/${pos}`, { book_id: 0 }), "Emptied");
      refresh();
    } else if (t.matches("[data-search]")) {
      t.disabled = true;
      t.textContent = "Looking… (a local AI can take a few minutes)";
      if (d.verified) { // search the text of the books NovelCheck read; a book counts only with a real passage as proof
        const job = await attempt(() => post(`/api/challenges/${c.id}/squares/${pos}/verify`));
        let r = null;
        for (let i = 0; job?.job && i < 1200; i++) {
          await new Promise((ok) => setTimeout(ok, 3000));
          r = await get(`/api/challenges/verify/${job.job}`).catch(() => null);
          if (!r || r.status !== "running") break;
          t.textContent = `Reading… ${r.done} of ${r.total} books, ${r.found} found`;
        }
        if (r?.status === "done") toast(`Found ${r.found} book${r.found === 1 ? "" : "s"} with proof`);
        else toast(r?.error || "The search didn't finish", true);
        return squarePanel(box, c, pos, refresh);
      }
      const job = await attempt(() => post("/api/collections/ai", { theme: `${d.square.prompt}. ${d.square.meaning || ""}` }));
      let r = null;
      for (let i = 0; job?.job && i < 200; i++) {
        await new Promise((ok) => setTimeout(ok, 3000));
        r = await get(`/api/collections/ai/${job.job}`).catch(() => null);
        if (!r || r.status !== "running") break;
      }
      if (r?.status === "done") {
        const picks = r.picks.map((p) => ({ id: p.book.id, reason: p.reason }));
        await attempt(() => put(`/api/challenges/${c.id}/squares/${pos}/picks`, { picks }), `Found ${picks.length} books`);
      } else toast(r?.error || "The AI search didn't finish", true);
      squarePanel(box, c, pos, refresh);
    }
  };
  box.querySelector("[data-rule]")?.addEventListener("change", async (e) => {
    await attempt(() => put(`/api/challenges/${c.id}/squares/${pos}`, { rule: e.target.value }), "Changed");
    squarePanel(box, c, pos, refresh);
  });
}

function goalHTML(c, family) {
  const total = family.reduce((n, p) => n + p.amount, 0);
  const fmt = (n) => (c.unit === "hours" ? n.toFixed(1) : String(n));
  return `<div class="card space-y-2 p-3"><p><b>${fmt(total)} of ${c.goal} ${c.unit}</b> together, ${esc(c.starts)} to ${esc(c.ends)}</p>
    <span class="block h-2 overflow-hidden rounded-full bg-slate-800"><span class="block h-2 bg-indigo-400" data-pct="${Math.min(100, (100 * total) / c.goal).toFixed(1)}"></span></span>
    <div class="grid grid-cols-2 gap-2">${family.map((p) => `<div class="rounded-lg bg-slate-800 p-2 text-center"><b class="text-lg">${fmt(p.amount)}</b><span class="block text-xs text-slate-400">${esc(p.name)}</span></div>`).join("")}</div>
    <p class="text-xs text-slate-400">${c.unit === "hours" ? "Hours come from KOReader's reading statistics and NovelCheck's reader." : "Books count when they're marked finished on the Nightstand, or finished on an imported list."}</p></div>`;
}

export async function renderChallengeBoard(view) {
  const id = Number(new URLSearchParams(location.hash.split("?")[1] || "").get("id"));
  const draw = async (open = -1) => {
    const d = await get(`/api/challenges/${id}`).catch(() => null);
    if (!view.isConnected) return;
    if (!d) return (view.innerHTML = `<a href="#/challenges" class="btn-ghost">‹ Challenges</a><p class="text-slate-400">That challenge isn't there.</p>`);
    const c = { ...d.challenge, rules: d.rules };
    const marks = new Map(d.marks.map((m) => [m.pos, m]));
    const head = `<a href="#/challenges" class="btn-ghost mb-2 inline-flex px-3 py-1">‹ Challenges</a><h1 class="mb-1 page-title">${esc(c.name)}</h1>`;
    const remove = d.may_change ? `<button type="button" data-delete class="btn-ghost mt-4 text-sm">Remove this challenge</button>` : "";
    if (c.kind === "goal") {
      view.innerHTML = head + goalHTML(c, d.family || []) + remove;
    } else {
      view.innerHTML = `${head}<p class="mb-3 text-sm text-slate-400">Your board: ${marks.size} of ${c.squares.length} squares · tap a square</p>
        <div class="ch-grid mb-3">${c.squares.map((s) => {
          const m = marks.get(s.pos);
          return `<button type="button" data-sq="${s.pos}" aria-label="${esc(s.prompt)}${s.meaning ? ": " + esc(s.meaning) : ""}" class="ch-sq rounded-md ${m ? "done bg-indigo-400 text-slate-950" : "bg-slate-800"}${s.pos === open ? " ring-2 ring-indigo-400" : ""}" title="${esc(s.prompt)}">${esc(m ? m.title : s.prompt)}</button>`;
        }).join("")}</div><div id="ch-panel"></div>${remove}`;
      const panel = view.querySelector("#ch-panel");
      view.querySelector(".ch-grid").onclick = (e) => {
        const b = e.target.closest("[data-sq]");
        if (b) draw(Number(b.dataset.sq));
      };
      if (open >= 0) squarePanel(panel, c, open, () => draw(open));
    }
    setBars(view);
    view.querySelector("[data-delete]")?.addEventListener("click", async (e) => {
      if (e.target.dataset.sure !== "1") {
        e.target.dataset.sure = "1";
        e.target.textContent = "Tap again to remove it for everyone";
        return;
      }
      if ((await attempt(() => del(`/api/challenges/${id}`), "Removed")) !== undefined) location.hash = "#/challenges";
    });
  };
  view.innerHTML = `<p class="text-slate-400">Loading…</p>`;
  await draw();
}
