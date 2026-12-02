// "Set this up for me" on Admin → AI & Scans → Machines & costs: picks the best model on the suggestion list that fits
// the card, asks before downloading it, then fills in the settings (the page's Save bar keeps them).
import { get, post, qs } from "./api.js";
import { attempt, toast } from "./ui.js";
import { jobsOf } from "./modeljobs.js";

// setField fills in a settings field the way typing would, so the Save bar notices.
export function setField(form, key, value) {
  const f = form.querySelector(`[data-key="${key}"]`);
  if (!f) return;
  f.value = value;
  f.dispatchEvent(new Event("input", { bubbles: true }));
  f.dispatchEvent(new Event("change", { bubbles: true }));
}

// setup picks the best model that fits, asks before downloading it, then fills in the settings.
export async function setup(host, form, base, vram, models, paint, keys = { rate: "llm_model", deep: "deep_read_model", photos: "vision_model" }) {
  const out = host.querySelector("[data-setup-out]");
  if (!vram) return void (out.innerHTML = `<p class="text-amber-300">Choose your card's memory first (the menu above), so I don't pick a model that is too big.</p>`);
  const rec = await attempt(() => get("/api/admin/ollama/gpu" + qs({ url: base, vram_gb: vram })));
  const pick = rec?.models.find((m) => m.fit === "best" || m.fit === "best_powerful");
  if (!pick) return void (out.innerHTML = `<p class="text-amber-300">No model on my list fits a ${vram} GB card with working room. Pick one by hand below.</p>`);
  const have = models.some((m) => m.name === pick.name || m.name === pick.name + ":latest");
  if (!have && !confirm(`Download ${pick.label} (${pick.size_gb} GB) onto your Ollama machine? It can take a long while. ${pick.note}.\n\nMy list of suggestions was last written ${rec.catalog_written}, so newer models may suit you better.`)) return;
  if (!have) {
    if (!(await attempt(() => post("/api/admin/ollama/pull", { url: base, model: pick.name })))) return;
    for (;;) {
      await new Promise((r) => setTimeout(r, 2000));
      const s = await get("/api/admin/ollama/pull").catch(() => null);
      if (!host.isConnected) return;
      out.textContent = s ? (s.error ? `Problem: ${s.error}` : `Downloading ${pick.name}: ${Math.round(s.percent || 0)}%`) : "";
      if (s && !s.active) { if (s.error || !s.done) return; break; }
    }
  }
  const set = (k, v) => setField(form, k, v);
  if (keys.rate) set(keys.rate, pick.name);
  if (keys.deep && jobsOf(pick.name).deep !== "weak") set(keys.deep, pick.name);
  const eyes = keys.photos && (await get("/api/admin/ollama/models" + qs({ url: base })).catch(() => ({ models: [] }))).models.find((m) => jobsOf(m.name).photos);
  if (eyes) set(keys.photos, eyes.name);
  toast("Filled in. Press Save at the bottom to keep it.");
  paint();
}
