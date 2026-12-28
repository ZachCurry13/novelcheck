// Admin → AI & Scans → Machines & costs, top: the machines a question travels through (main AI, backup AI, Deep Scan
// machine; see aitiers.js), each with its setup and test buttons and its models best first. The manual menus and the
// other controls sit under "More options". Choices fill in the settings; the page's Save bar keeps them.
import { get, post, qs } from "./api.js";
import { esc, attempt, toast } from "./ui.js";
import { renderAICards, box } from "./aijobscards.js";
import { JOBS } from "./aijobsrank.js";
import { setup, setField } from "./aisetup.js";
import { tiersOf, renderTier } from "./aitiers.js";
import { setBars } from "./progress.js";

const vramKey = (u) => `nc:vram:${u}`; // the same place the Ollama finder remembers it
const mem = (fn) => { try { return fn(); } catch { return ""; } };
const split = (s) => (s || "").split(",").map((x) => x.trim()).filter(Boolean);

async function cardMemory(base) {
  const saved = Number(mem(() => localStorage.getItem(vramKey(base))));
  if (saved > 0) return saved;
  const g = await get("/api/admin/ollama/gpu" + qs({ url: base })).catch(() => null);
  return g && ["about", "at_least", "manual"].includes(g.gpu.kind) ? Math.round(g.gpu.vram_bytes / (1 << 30)) : 0;
}

export async function renderAIJobs(host, form, settings) {
  const val = (k) => form.querySelector(`[data-key="${k}"]`)?.value ?? settings[k] ?? "";
  const tiers = tiersOf(settings);
  let timer = 0, fresh = false; // the status answer is kept for minutes; ask afresh while a test runs
  const infos = {};
  const paint = async () => {
    clearTimeout(timer);
    const st = await get("/api/admin/aitools" + (fresh ? "?fresh=1" : "")).catch(() => ({}));
    await Promise.all(tiers.map(async (t) => {
      const vram = t.base ? await cardMemory(t.base) : 0, own = Object.values(st.results || {}).filter((b) => b.ai === t.bench);
      let models = split(val(t.modelKey)).map((name) => ({ name })), error = "";
      if (t.base) {
        const r = await get("/api/admin/ollama/models" + qs({ url: t.base, ...(vram ? { vram_gb: vram } : {}) })).catch((e) => ({ error: e.message }));
        if (r.error) error = `Couldn't reach Ollama at ${t.base}: ${r.error}`; else models = r.models;
      }
      infos[t.id] = { models, vram, bench: own, resting: st.resting || {}, busy: !!st.benching, error };
    }));
    if (!host.isConnected) return;
    const current = {};
    for (const t of tiers) for (const j of t.jobs) current[j.key] = split(val(j.key))[0] || (j.blank && split(val(j.blank))[0]) || "";
    const pct = st.bench_total ? Math.round((100 * st.bench_done) / st.bench_total) : 0;
    const manual = tiers.flatMap((t) => t.jobs).map((j) => `<label class="block text-sm">${j.icon} ${j.title}<input data-job="${j.key}" value="${esc(val(j.key))}" class="input mt-1 w-full py-1 text-sm" placeholder="${j.key === "deep_read_model" ? "Same as rating books" : j.key === "vision_model" ? "Picked automatically" : ""}"></label>`).join("");
    host.innerHTML = `<div class="card space-y-2"><h3 class="text-lg font-semibold">🤖 AI</h3><p class="text-sm text-slate-400">Every rating goes down this list until one answers.</p>
      ${st.benching ? `<div class="rounded-lg bg-slate-800/60 p-3"><p class="text-sm font-semibold">Testing… ${st.bench_done} of ${st.bench_total}</p><div class="my-1 h-2 overflow-hidden rounded bg-slate-800"><div class="h-2 bg-indigo-500" data-pct="${pct}"></div></div><p class="text-xs text-slate-400">Trying ${esc(st.bench_model || "")}. You can leave this page.</p></div>` : ""}
      ${tiers.map((t) => renderTier(t, settings, infos[t.id], current).replace("</details></div>", `</details>${infos[t.id].error ? `<p class="text-sm text-amber-300">${esc(infos[t.id].error)}</p>` : ""}</div>`)).join("")}
      <p class="text-xs text-slate-400">"Read it right" means the answer matched on six well-known books, two short passages and one drawn cover: a good hint, not proof for your own books. Fit uses each model's file size plus about 1.5 GB of working room. "Use this" fills in a setting; press Save at the bottom to keep it.</p>
      <details class="pt-1"><summary class="cursor-pointer text-sm text-slate-400">More options</summary><div class="mt-2 space-y-3"><div class="space-y-2 rounded-lg bg-slate-800/60 p-3"><p class="font-semibold">Choose by hand</p>${manual}</div><div data-cards class="space-y-3"></div></div></details></div>`;
    setBars(host);
    renderAICards(host.querySelector("[data-cards]"), settings, st, infos.main?.vram || 0);
    fresh = !!st.benching;
    if (st.benching) timer = setTimeout(paint, 4000);
    const tierOf = (el) => tiers.find((t) => t.id === (el.dataset.test || el.dataset.setup || el.dataset.online || el.dataset.vram));
    host.onchange = (e) => {
      if (e.target.matches("[data-job]")) { setField(form, e.target.dataset.job, e.target.value.trim()); paint(); }
      else if (e.target.matches("[data-vram]") && e.target.value !== "") { const t = tierOf(e.target); mem(() => localStorage.setItem(vramKey(t.base), e.target.value)); paint(); }
    };
    host.onclick = async (e) => {
      const use = e.target.closest("[data-use]");
      if (use) {
        const key = use.dataset.use, name = use.dataset.name;
        setField(form, key, use.dataset.list ? [name, ...split(val(key)).filter((m) => m !== name)].join(", ") : name);
        return void paint();
      }
      const b = e.target.closest("[data-setup],[data-online],[data-test]");
      if (!b) return;
      const t = tierOf(b), info = infos[t.id];
      if (b.dataset.online) {
        form.querySelector(`[data-key="${t.id === "backup" ? "backup_llm_base_url" : "llm_base_url"}"]`)?.scrollIntoView({ behavior: "smooth", block: "center" });
        return toast("Change the provider, key or model in the AI settings below, then press Save.");
      }
      if (b.dataset.setup) {
        const keys = t.id === "main" ? { rate: "llm_model", deep: t.deepOn ? null : "deep_read_model", photos: "vision_model" } : t.id === "backup" ? { rate: "backup_llm_model" } : { deep: "deep_llm_model" };
        return setup(b.closest(".rounded-xl"), form, t.base, info.vram, info.models, paint, keys);
      }
      const names = t.local ? info.models.filter((m) => m.fit !== "too_big").map((m) => m.name) : undefined;
      if (t.local && !names.length) return toast("No installed model fits this card. Install one first.");
      const what = t.local ? `Test ${names.length} installed model${names.length === 1 ? "" : "s"} on a few questions with known answers? It can take several minutes, and that machine is busy meanwhile.` : "Send about 11 short questions with known answers to your online service? It may use a little of your credit.";
      if (!confirm(`${what} Nothing is changed.`)) return;
      if (await attempt(() => post("/api/admin/aitools/bench", { which: t.which, models: names }), "Test started")) { fresh = true; paint(); }
    };
  };
  await paint();
}
