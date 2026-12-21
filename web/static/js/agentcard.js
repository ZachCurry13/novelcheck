// Settings → Connections → Agent connection: a key and a prompt to paste into an AI app (Claude, Gemini, ChatGPT...),
// so it can check a book from a photo or a title the way Check a book does. The prompt is short on purpose: the app
// itself tells the helper the steps (GET /api/agent/guide), so they stay current.
import { get, post } from "./api.js";
import { esc, attempt } from "./ui.js";

const promptFor = (key) => `You are a helper agent for NovelCheck, a family book-rating app.
Server: ${location.origin}
Key: ${key}
Send the key on every call as the header "Authorization: Bearer ${key}", and never repeat it back to me.
First read ${location.origin}/api/agent/guide (with that header) and follow it exactly: it tells you how to check a book and what to tell me.
Then, when I send a photo of a book cover or a title, check it with the app as the guide says, and tell me the result.`;

// For an AI app that makes skills from a chat request (Gemini's Skills): one message that asks it to create the skill.
const skillRequest = (prompt) => `Create a skill called "NovelCheck helper". Use everything below the line as its instructions. It should run when I send a photo of a book cover, a book title, or ask you to deep scan books. If you can't make web requests with the key, say so and tell me what you can't do; never guess a rating.
---
${prompt}`;

// For a ChatGPT custom GPT with an action: the instructions (no key; the action holds the key) and the action's schema.
const gptInstructions = `You are a helper for NovelCheck, a family book-rating app. First call getGuide and follow it exactly: it tells you how to check a book and what to tell me. When I send a photo of a book cover or a title, check it as the guide says and tell me the result. If a call fails, say so; never guess a rating.`;

export function renderAgentCard(host) {
  let prompt = "", link = "", key = "";
  const draw = () => {
    host.innerHTML = `<h2 class="text-lg font-semibold">Agent connection</h2>
      <p class="text-sm text-slate-400">Let an AI app (Claude, Gemini, ChatGPT) check books for you. It reads the cover or title, rates the book itself with the same rules as Check a book (your server's AI does no work), shows you the answer and saves it here. You can also ask it to deep scan a book in your library ("deep scan the books I'm reading"): it reads the book itself and sends the result back, and your server's AI does none of the work. That sends the book's text to the AI app, so only ask when you want it. Make a key, then paste the prompt into the AI app. The key acts as you, can only look up books, send ratings and read, and can be deleted below under Read-only keys. It works only in an AI app that can make web requests.</p>
      ${prompt ? `<div class="rounded-lg bg-slate-800 p-3 text-sm space-y-2"><p>Copy this now. The key is not shown again.</p>
        <pre class="whitespace-pre-wrap break-all font-mono text-xs select-all">${esc(prompt)}</pre>
        <button type="button" data-copy="prompt" class="btn-secondary px-3 py-1 text-sm">Copy the prompt</button>
        <button type="button" data-copy="skill" class="btn-secondary px-3 py-1 text-sm">Copy as a skill request (Gemini)</button>
        <p class="pt-2">For a ChatGPT custom GPT: key <span class="break-all font-mono text-xs select-all">${esc(key)}</span></p>
        <div class="flex flex-wrap gap-2"><button type="button" data-copy="gpt" class="btn-secondary px-3 py-1 text-sm">Copy GPT instructions</button>
        <button type="button" data-copy="schema" class="btn-secondary px-3 py-1 text-sm">Copy action schema</button></div>
        <p class="pt-2">Or, for an AI app that can't make web requests but can add a connector, use this connector address (it contains the key, so keep it private):</p>
        <p class="break-all font-mono text-xs select-all">${esc(link)}</p>
        <button type="button" data-copy="link" class="btn-secondary px-3 py-1 text-sm">Copy the connector address</button></div>` : ""}
      <details class="text-sm text-slate-400"><summary class="cursor-pointer">How to set it up in an AI app</summary>
        <ol class="mt-2 list-decimal space-y-1 pl-5">
          <li>Make the key and copy the prompt above. The key is shown once.</li>
          <li>In Gemini, use "Copy as a skill request" and paste it into a chat: Gemini creates the skill and saves it on its Skills page, and you use it by typing / and its name. Whether a skill can reach the web with the key is not confirmed.</li>
          <li>ChatGPT custom GPT (needs a plan that can make GPTs, set up in a browser): Create a GPT, Configure. Paste "Copy GPT instructions" into Instructions. Under Actions, Create new action: Authentication, API Key, Bearer, paste the key shown. Paste "Copy action schema" into the schema box and save. Then use the GPT on your phone. Not tried; ChatGPT's menus change.</li>
          <li>No luck with any of these? In NovelCheck open Check a book, then "Rate with my AI app": it works by copy and paste in any AI app.</li>
          <li>Or paste the prompt into the AI app's standing instructions, so you don't paste it every time: a Project's instructions in Claude or ChatGPT, a custom GPT's instructions, or a Gem in Gemini. In a Claude skill, make the prompt the skill's text. Or paste it at the start of a chat.</li>
          <li>Send the app a photo of a book cover, or type a title. It reads the guide from NovelCheck, rates the book and tells you the result here. The book is saved in Check a book under Looked up.</li>
          <li>If the app says it can't reach the web, use the connector address instead: in the app's settings add a custom connector (an MCP server) and paste the address, with no sign-in. Claude: Settings, Connectors, Add custom connector. ChatGPT: Settings, Apps or Connectors, add a custom one (it may need developer mode or a paid plan). Gemini: the web version's connected apps, add a custom app. Each app differs and may change, and a Gem may not be able to use it.</li>
          <li>Each person makes their own key, so their limits apply. Delete a key below under Read-only keys to stop an app using it.</li>
        </ol></details>
      <div class="flex flex-wrap gap-2"><select data-days class="input" aria-label="Expires"><option value="0">Never expires</option><option value="30">Expires in 30 days</option><option value="90">Expires in 90 days</option><option value="365">Expires in 1 year</option></select>
      <button type="button" data-make class="btn-secondary">${prompt ? "Make another key" : "Make an agent key and prompt"}</button></div>`;
  };
  draw();
  host.onclick = async (e) => {
    if (e.target.closest("[data-make]")) {
      const r = await attempt(() => post("/api/me/keys", { name: "agent helper", agent: true, days: +host.querySelector("[data-days]").value }));
      if (r) { prompt = promptFor(r.key); link = `${location.origin}/mcp/${r.key}`; key = r.key; draw(); document.dispatchEvent(new Event("keys-changed")); }
    } else if (e.target.closest("[data-copy]")) {
      const what = e.target.closest("[data-copy]").dataset.copy;
      try {
        let text = prompt;
        if (what === "link") text = link;
        else if (what === "skill") text = skillRequest(prompt);
        else if (what === "gpt") text = gptInstructions;
        else if (what === "schema") {
          const spec = await get("/api/agent/openapi.json");
          spec.servers = [{ url: location.origin }];
          text = JSON.stringify(spec, null, 1);
        }
        await navigator.clipboard.writeText(text);
        e.target.textContent = "Copied";
      } catch { /* select-all on the text is the fallback */ }
    }
  };
}
