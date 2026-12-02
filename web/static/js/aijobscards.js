// The cards under the job rows on Admin → AI & Scans → Machines & costs: how long a model stays loaded, overnight
// updates (off unless switched on), and the newest models that would fit the card. These save at once.
import { put } from "./api.js";
import { esc, attempt } from "./ui.js";

export const box = (title, body) => `<div class="space-y-2 rounded-lg bg-slate-800/60 p-3"><p class="font-semibold">${title}</p>${body}</div>`;

// fitsCard: a library model with at least one size that runs fast on a card of vram GB (rough sizes).
const fitting = (m, vram) => (m.sizes || []).filter((_, i) => (m.est_gb || [])[i] > 0 && m.est_gb[i] + 1.5 <= vram);

export function renderAICards(host, settings, st, vram) {
  const keep = settings.ai_keep_warm || "";
  const lib = vram ? (st.library || []).map((m) => ({ m, ok: fitting(m, vram) })).filter((x) => x.ok.length).slice(0, 6) : [];
  host.innerHTML = `
    ${box("Keep a model loaded", `<p class="text-xs text-slate-400">The first request after a quiet spell waits while the model loads: a few seconds for a small model, longer for a big one. Ollama unloads a model after 5 idle minutes. This can hold it longer, but only after it was used; it never loads one by itself, and a loaded model uses your card's memory.</p>
      <select data-warm class="input w-auto max-w-full py-1 text-sm"><option value="">Ollama's own 5 minutes</option><option value="1h">1 hour after its last use</option><option value="always">Always</option></select>`)}
    ${box("Update models overnight", `<label class="flex items-start gap-2 text-sm"><input type="checkbox" data-auto class="mt-1" ${settings.ai_auto_update === "true" ? "checked" : ""}>
      <span>Download newer versions of my models between 1:00 and 5:00 on the server's clock. The old version is kept aside and put back if the new one can't answer a test question. It does not compare speed or quality, so look at the results afterward.</span></label>`)}
    ${box("Newest models in Ollama's library", `${st.library_error ? `<p class="text-xs text-amber-300">Couldn't read the list: ${esc(st.library_error)}</p>` : ""}
      ${lib.length ? `<ul class="space-y-1 text-sm">${lib.map(({ m, ok }) => `<li><b>${esc(m.name)}</b> <span class="text-xs text-slate-400">${ok.map(esc).join(", ")} · ${(m.caps || []).map(esc).join(", ")}</span><br><span class="text-xs text-slate-400">${esc((m.note || "").slice(0, 140))}</span></li>`).join("")}</ul>
        <p class="text-xs text-slate-400">Only models with a size that should fit your card. Sizes are rough guesses from the parameter count, and these models are new: not tested here. Nothing is downloaded from this list.</p>`
        : `<p class="text-sm text-slate-400">${vram ? "Nothing new that fits your card." : "Tell me your card's memory above to see which new models fit."}</p>`}`)}`;
  host.querySelector("[data-warm]").value = keep;
  host.onchange = (e) => {
    if (e.target.matches("[data-warm]")) attempt(() => put("/api/admin/settings", { ai_keep_warm: e.target.value }), "Saved");
    if (e.target.matches("[data-auto]")) attempt(() => put("/api/admin/settings", { ai_auto_update: String(e.target.checked) }), e.target.checked ? "Overnight updates are on" : "Overnight updates are off");
  };
}
