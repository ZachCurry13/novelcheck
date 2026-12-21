// Agent connection: the steps for each AI app, and the messages to paste. The connector address carries the key; the
// skill message has none, it only tells the AI app to use the connector.
import { esc } from "./ui.js";

export const APPS = ["Gemini", "Claude", "ChatGPT", "Another one"];

export const skillMessage = `Create a skill called "NovelCheck helper". Use everything below the line as its instructions. It should run when I send a photo of a book cover, a book title, or ask you to deep scan books.
---
You are a helper for NovelCheck, a family book-rating app. Use the NovelCheck connector for everything (if you are not using it, I will type @NovelCheck). When I send a photo of a book cover or a title: call look_up_book with the title and author. If the book is already rated, show me that rating. If not, rate it yourself by the rules the tool returns, show me the result, and send it with send_rating. When I ask you to deep scan a book ("deep scan the books I'm reading", "the next five on my nightstand", or a title): find it with find_books, ask me to confirm first because the book's text comes to you, then read it with deep_scan_next and deep_scan_answer, one question at a time. If a tool fails, say what failed. Never guess a rating and never use your own opinion of a book.`;

const li = (html) => `<li>${html}</li>`;
const COMPUTER = `You need the address on a computer. Tap <b>Copy the address</b> above, open your email app, write a new email <b>to yourself</b>, paste the address in it and send it. Then open that email on the computer and copy the address from it. (Or open NovelCheck on the computer and do step 1 there.)`;

export const gptInstructions = `You are a helper for NovelCheck, a family book-rating app. First call getGuide and follow it exactly: it tells you how to check a book and what to tell me. When I send a photo of a book cover or a title, check it as the guide says and tell me the result. When I ask you to deep scan a book, do that as the guide says. If a call fails, say so; never guess a rating.`;

// stepsFor: the numbered steps for one AI app (December 2026). Gemini's worked in a real test; the others come from each
// app's help pages.
export function stepsFor(app) {
  if (app === "Gemini") {
    return [li(`Tap <b>Copy the address</b> above. Then open <b>gemini.google.com</b> in a browser (your phone's browser works; the Gemini app itself doesn't have this setting) and sign in to Gemini.`),
      li(`Open <b>Settings</b>, then <b>Connected Apps</b> (or <b>Personal Intelligence</b> if you don't see it), then <b>Add a custom app</b>. Name it NovelCheck, paste the address and click <b>Next</b>. Gemini lists NovelCheck's five tools (look_up_book and so on): save it. It needs no sign-in, client ID or secret; if it asks for one, check that you pasted the whole address.`),
      li(`That is all the setup. In a Gemini chat, on the phone too, type <b>@NovelCheck</b> and a book title. Before Gemini saves something in NovelCheck it asks you: tap <b>Allow</b>. <b>Only if Gemini ignores NovelCheck</b> when you send a cover photo without the @, paste this message in any Gemini chat (your phone is fine): Gemini saves a "NovelCheck helper" skill so it uses NovelCheck by itself. It has no key in it.
        <textarea readonly rows="4" class="input mt-1 w-full font-mono text-xs select-all">${esc(skillMessage)}</textarea>
        <button type="button" data-copy="skill" class="btn-secondary mt-1 px-3 py-1 text-sm">Copy the skill message</button>`)];
  }
  if (app === "Claude") {
    return [li(COMPUTER),
      li(`On a computer, open <b>claude.ai</b>, then <b>Settings</b>, <b>Connectors</b>, <b>Add custom connector</b>. Name it NovelCheck and paste the address. No sign-in is needed. It shows up in the Claude app on your phone too.`)];
  }
  if (app === "ChatGPT") {
    return [li(COMPUTER),
      li(`On a computer, open <b>chatgpt.com</b>, then <b>Settings</b>, <b>Apps</b> (or <b>Connectors</b>), and add a custom one with the address and no sign-in. OpenAI lists this for some plans only and may ask for developer mode.`),
      li(`No custom connector on your plan? Try a custom GPT: open <b>Extra</b> below and follow its ChatGPT steps.`)];
  }
  return [li(`Add the address as a custom connector (an MCP server, no sign-in) in the app's settings. If it can't add connectors, use <b>Extra</b> below, or open Check a book and use <b>Rate with my AI app</b>, which works by copy and paste in any AI app.`)];
}
