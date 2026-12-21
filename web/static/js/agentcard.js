// Settings → Connections → Agent connection: a connector address (it holds the key) and the steps to add it in an AI app
// (Gemini, Claude, ChatGPT), so the app can check a book from a photo or a title, and deep scan, the way Check a book does.
import { get, post } from "./api.js";
import { esc, attempt } from "./ui.js";
import { APPS, skillMessage, stepsFor, gptInstructions } from "./agentsteps.js";

// For an AI app that can make web requests with a header: the older paste-in prompt (it holds the key).
const promptFor = (key) => `You are a helper agent for NovelCheck, a family book-rating app.
Server: ${location.origin}
Key: ${key}
Send the key on every call as the header "Authorization: Bearer ${key}", and never repeat it back to me.
First read ${location.origin}/api/agent/guide (with that header) and follow it exactly: it tells you how to check a book and what to tell me.
Then, when I send a photo of a book cover or a title, check it with the app as the guide says, and tell me the result.`;

const copyBtn = (what, label) => `<button type="button" data-copy="${what}" class="btn-secondary px-3 py-1 text-sm">${label}</button>`;

export function renderAgentCard(host) {
  let key = "", app = "Gemini";
  const draw = () => {
    const link = `${location.origin}/mcp/${key}`;
    host.innerHTML = `<h2 class="text-lg font-semibold">Agent connection</h2>
      <p class="text-sm text-slate-400">Let an AI app (Gemini, Claude, ChatGPT) check books for you. Send it a photo of a cover or a title: it rates the book itself with the same rules as Check a book (your server's AI does no work), shows you the answer and saves it under Looked up. Ask it to deep scan a book in your library ("deep scan the books I'm reading") and it reads the book itself, which sends the book's text to the AI app, so only ask when you want it. The key acts as you, can only look up books, send ratings and read, and can be deleted below under Read-only keys.</p>
      <h3 class="font-semibold pt-2">Step 1 · Make your connector address</h3>
      ${key ? `<div class="rounded-lg bg-slate-800 p-3 text-sm space-y-2"><p>Copy it now. It holds the key, so keep it private. It is shown only once.</p>
        <p class="break-all font-mono text-xs select-all">${esc(link)}</p>${copyBtn("link", "Copy the address")}</div>` : ""}
      <div class="flex flex-wrap gap-2"><select data-days class="input" aria-label="Expires"><option value="0">Never expires</option><option value="30">Expires in 30 days</option><option value="90">Expires in 90 days</option><option value="365">Expires in 1 year</option></select>
      <button type="button" data-make class="btn-secondary">${key ? "Make a new address" : "Make my address"}</button></div>
      <h3 class="font-semibold pt-2">Step 2 · Which AI app do you use?</h3>
      <div class="flex flex-wrap gap-2">${APPS.map((a) => `<button type="button" data-app="${a}" class="${a === app ? "btn-primary" : "btn-secondary"} px-3 py-1 text-sm">${a}</button>`).join("")}</div>
      ${key ? "" : `<p class="rounded-lg border border-amber-600 p-2 text-sm text-amber-300">Make your address in step 1 first. It is only shown once, and these steps need it.</p>`}
      <ol class="list-decimal space-y-2 pl-5 text-sm">${stepsFor(app).join("")}</ol>
      <p class="text-xs text-slate-400">These steps come from each app's help pages and were not all tried. If a screen looks different or something fails, tell me which step.</p>
      <h3 class="font-semibold pt-2">Step 3 · Use it</h3>
      <p class="text-sm">Open a chat, type <b>@NovelCheck</b> and send a photo of a cover or a title (or ask "what can you do?"). Once your assistant uses it without the @, you can leave it out. The book appears in Check a book under Looked up.</p>
      <details class="text-sm text-slate-400"><summary class="cursor-pointer">Extra: for AI apps that can send web requests, or ChatGPT custom GPTs</summary>
        <div class="mt-2 space-y-2">
          <p>An app that can make web requests with a header can use this prompt (it holds the key) instead of the connector. An app that can't will say so. Open Check a book, then <b>Rate with my AI app</b>, for the copy-and-paste way that works anywhere.</p>
          ${key ? `<div class="flex flex-wrap gap-2">${copyBtn("prompt", "Copy the prompt")}${copyBtn("gpt", "Copy GPT instructions")}${copyBtn("schema", "Copy action schema")}</div>
          <p>ChatGPT custom GPT (a plan that can make GPTs, set up in a browser): Create a GPT, Configure. Paste the GPT instructions. Under Actions, Create new action, Authentication: API Key, Bearer, and paste this key: <span class="break-all font-mono text-xs select-all">${esc(key)}</span>. Paste the action schema and save.</p>` : `<p>Make your address in step 1 to see the key and copy buttons here.</p>`}
        </div></details>`;
  };
  draw();
  host.onclick = async (e) => {
    const a = e.target.closest("[data-app]");
    if (a) { app = a.dataset.app; draw(); return; }
    if (e.target.closest("[data-make]")) {
      const r = await attempt(() => post("/api/me/keys", { name: "agent helper", agent: true, days: +host.querySelector("[data-days]").value }));
      if (r) { key = r.key; draw(); document.dispatchEvent(new Event("keys-changed")); }
      return;
    }
    const c = e.target.closest("[data-copy]");
    if (!c) return;
    try {
      let text = "";
      if (c.dataset.copy === "link") text = `${location.origin}/mcp/${key}`;
      else if (c.dataset.copy === "skill") text = skillMessage;
      else if (c.dataset.copy === "prompt") text = promptFor(key);
      else if (c.dataset.copy === "gpt") text = gptInstructions;
      else {
        const spec = await get("/api/agent/openapi.json");
        spec.servers = [{ url: location.origin }];
        text = JSON.stringify(spec, null, 1);
      }
      await navigator.clipboard.writeText(text);
      c.textContent = "Copied";
    } catch { /* select-all on the text is the fallback */ }
  };
}
