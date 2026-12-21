// Settings → Connections → Agent connection: a key and a prompt to paste into an AI app (Claude, Gemini, ChatGPT...),
// so it can check a book from a photo or a title the way Check a book does. The prompt is short on purpose: the app
// itself tells the helper the steps (GET /api/agent/guide), so they stay current.
import { post } from "./api.js";
import { esc, attempt } from "./ui.js";

const promptFor = (key) => `You are a helper agent for NovelCheck, a family book-rating app.
Server: ${location.origin}
Key: ${key}
Send the key on every call as the header "Authorization: Bearer ${key}", and never repeat it back to me.
First read ${location.origin}/api/agent/guide (with that header) and follow it exactly: it tells you how to check a book and what to tell me.
Then, when I send a photo of a book cover or a title, check it with the app as the guide says, and tell me the result.`;

export function renderAgentCard(host) {
  let prompt = "";
  const draw = () => {
    host.innerHTML = `<h2 class="text-lg font-semibold">Agent connection</h2>
      <p class="text-sm text-slate-400">Let an AI app (Claude, Gemini, ChatGPT) check books for you. It reads the cover or title, rates the book itself with the same rules as Check a book (your server's AI does no work), shows you the answer and saves it here. Make a key, then paste the prompt into the AI app. The key acts as you, can only look up books, send ratings and read, and can be deleted below under Read-only keys. It works only in an AI app that can make web requests.</p>
      ${prompt ? `<div class="rounded-lg bg-slate-800 p-3 text-sm space-y-2"><p>Copy this now. The key is not shown again.</p>
        <pre class="whitespace-pre-wrap break-all font-mono text-xs select-all">${esc(prompt)}</pre>
        <button type="button" data-copy class="btn-secondary px-3 py-1 text-sm">Copy the prompt</button></div>` : ""}
      <details class="text-sm text-slate-400"><summary class="cursor-pointer">How to set it up in an AI app</summary>
        <ol class="mt-2 list-decimal space-y-1 pl-5">
          <li>Make the key and copy the prompt above. The key is shown once.</li>
          <li>Paste the prompt into the AI app's standing instructions, so you don't paste it every time: a Project's instructions in Claude or ChatGPT, a custom GPT's instructions, or a Gem in Gemini. In a Claude skill, make the prompt the skill's text. Or paste it at the start of a chat.</li>
          <li>Send the app a photo of a book cover, or type a title. It reads the guide from NovelCheck, rates the book and tells you the result here. The book is saved in Check a book under Looked up.</li>
          <li>If the app says it can't reach the web, it can't be used this way: use one that can make web requests (for example with a tool, connector or code running turned on).</li>
          <li>Each person makes their own key, so their limits apply. Delete a key below under Read-only keys to stop an app using it.</li>
        </ol></details>
      <div class="flex flex-wrap gap-2"><select data-days class="input" aria-label="Expires"><option value="0">Never expires</option><option value="30">Expires in 30 days</option><option value="90">Expires in 90 days</option><option value="365">Expires in 1 year</option></select>
      <button type="button" data-make class="btn-secondary">${prompt ? "Make another key" : "Make an agent key and prompt"}</button></div>`;
  };
  draw();
  host.onclick = async (e) => {
    if (e.target.closest("[data-make]")) {
      const r = await attempt(() => post("/api/me/keys", { name: "agent helper", agent: true, days: +host.querySelector("[data-days]").value }));
      if (r) { prompt = promptFor(r.key); draw(); document.dispatchEvent(new Event("keys-changed")); }
    } else if (e.target.closest("[data-copy]")) {
      try { await navigator.clipboard.writeText(prompt); e.target.textContent = "Copied"; } catch { /* select-all on the text is the fallback */ }
    }
  };
}
