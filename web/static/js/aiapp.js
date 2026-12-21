// Check a book → Rate with my AI app: the copy-and-paste way. NovelCheck gives the rules and the book, you paste them into
// any AI app (ChatGPT, Gemini, Claude...), then paste its JSON answer back. Same checks and saving as the agent calls.
import { post } from "./api.js";
import { $, esc, attempt } from "./ui.js";

const rated = (b) => `<div class="card space-y-1 text-sm"><p class="font-semibold">${esc(b.title)} <span class="text-slate-400">${esc(b.author)}</span></p>
  <p>Spice level ${b.spice_level ?? "?"}${b.spice_reason ? ": " + esc(b.spice_reason) : ""}</p>${b.summary_verdict ? `<p class="text-slate-400">${esc(b.summary_verdict)}</p>` : ""}
  <p><a class="underline" href="#/library?book=${b.id}">Open the book</a></p></div>`;

export async function renderAiApp(view) {
  view.innerHTML = `<div class="mx-auto max-w-xl space-y-4">
    <div><h1 class="page-title">Rate with my AI app</h1>
    <p class="text-sm text-slate-400">No server AI needed. Get the rules here, paste them into an AI app, then paste its answer back to save the rating.</p></div>
    <form id="look" class="space-y-2"><input name="title" required class="input w-full" placeholder="Title"><input name="author" class="input w-full" placeholder="Author">
      <button class="btn-primary w-full">1. Get the rules</button></form>
    <div id="out" class="space-y-3" aria-live="polite"></div></div>`;
  const out = $("#out", view);
  $("#look", view).onsubmit = async (e) => {
    e.preventDefault();
    const r = await attempt(() => post("/api/agent/check", { title: e.target.title.value, author: e.target.author.value }));
    if (!r) return;
    if (r.rated) { out.innerHTML = `<p class="text-sm">NovelCheck already has a rating:</p>${rated(r.book)}`; return; }
    const ask = `${r.rules}\n\n---\nRate this book by the rules above. Reply with only the JSON answer.\n\n${r.question}`;
    out.innerHTML = `<p class="text-sm">2. Copy this into your AI app:</p>
      <textarea readonly rows="6" class="input w-full font-mono text-xs select-all">${esc(ask)}</textarea>
      <button type="button" id="copy" class="btn-secondary w-full">Copy it</button>
      <p class="text-sm">3. Paste the AI app's answer here:</p>
      <textarea id="answer" rows="6" class="input w-full font-mono text-xs" placeholder="Paste the JSON answer"></textarea>
      <button type="button" id="save" class="btn-primary w-full">Save the rating</button><div id="done"></div>`;
    $("#copy", out).onclick = async (ev) => {
      try { await navigator.clipboard.writeText(ask); ev.target.textContent = "Copied"; } catch { /* select the text by hand */ }
    };
    $("#save", out).onclick = async () => {
      const s = await attempt(() => post("/api/agent/ratings", { book_id: r.book_id, verdict: $("#answer", out).value }));
      if (s) $("#done", out).innerHTML = `<p class="pt-2 text-sm">Saved:</p>${rated(s.book)}`;
    };
  };
}
