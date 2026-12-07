// A small record of what happens in this browser: pages opened, buttons pressed
// (their labels, never what is typed), failed requests and errors. It stays in
// this browser until someone copies it from Settings → Developer.
const KEY = "nc:debuglog";
const MAX = 250;
let lines = [];
try {
  lines = JSON.parse(sessionStorage.getItem(KEY) || "[]");
} catch {
  lines = [];
}

const stamp = () => new Date().toISOString().slice(11, 19);

const AUTO = "nc:autosend";
export const autoSendOn = () => {
  try {
    return localStorage.getItem(AUTO) !== "0";
  } catch {
    return true;
  }
};
export function setAutoSend(on) {
  try {
    localStorage.setItem(AUTO, on ? "1" : "0");
  } catch {
    /* kept for this visit only */
  }
}

// Any error (a script error, a request the server failed on, or an error the app showed you) sends this record to
// NovelCheck by itself (when allowed), never what was typed: each different error once every ten minutes, and
// at most a dozen reports an hour, so one fault repeating can't flood the bug report.
const sentAt = new Map();
let sentThisHour = [];
let sending = false;
function autoSend(why) {
  if (!autoSendOn() || sending) return;
  const key = why.replace(/\d+/g, "#");
  const now = Date.now();
  sentThisHour = sentThisHour.filter((t) => now - t < 60 * 60 * 1000);
  if (now - (sentAt.get(key) || 0) < 10 * 60 * 1000 || sentThisHour.length >= 12) return;
  sentAt.set(key, now);
  sentThisHour.push(now);
  sending = true;
  setTimeout(async () => {
    try {
      const v = document.querySelector("[data-app-version]")?.textContent?.trim() || "";
      await fetch("/api/me/bug-report", {
        method: "POST", credentials: "same-origin",
        headers: { "Content-Type": "application/json", "X-NovelCheck": "1" },
        body: JSON.stringify({ text: `AUTOMATIC (${why})\n\n${report(v)}` }),
      });
    } catch {
      /* offline: the record is still here to send by hand */
    }
    sending = false;
  }, 3000);
}

// While an admin has debug recording on, activityrec.js takes every note too (setSink).
let sink = null;
export const setSink = (f) => {
  sink = f;
};

export function note(kind, msg) {
  sink?.(kind, String(msg));
  if (kind === "error" || kind === "shown-error" || (kind === "net" && /-> 5\d\d/.test(String(msg)))) autoSend(String(msg).slice(0, 80));
  lines.push(`${stamp()} [${kind}] ${String(msg).replace(/\s+/g, " ").slice(0, 300)}`);
  if (lines.length > MAX) lines = lines.slice(-MAX);
  try {
    sessionStorage.setItem(KEY, JSON.stringify(lines));
  } catch {
    /* private mode: kept in memory only */
  }
}

export function clearNotes() {
  lines = [];
  try {
    sessionStorage.removeItem(KEY);
  } catch {
    /* nothing to clear */
  }
}

// report is the text to copy: the app's version and device, then the record.
export function report(version = "") {
  return [`NovelCheck web report · ${new Date().toISOString()}`, `App ${version || "?"} · ${navigator.userAgent}`,
    `Screen ${innerWidth}x${innerHeight} · online ${navigator.onLine} · page ${location.hash || "/"}`,
    `Time zone ${Intl.DateTimeFormat().resolvedOptions().timeZone} (UTC offset ${-new Date().getTimezoneOffset()} min) · the times below are UTC`, "", ...lines].join("\n");
}

const label = (el) => (el.getAttribute("aria-label") || el.dataset.act || el.id || el.textContent || el.tagName).trim().replace(/\s+/g, " ").slice(0, 60);

export function startRecording() {
  document.addEventListener("click", (e) => {
    const el = e.target.closest?.("button, a, summary, [data-act], [role=button]");
    if (el) note("tap", `${el.tagName.toLowerCase()} ${label(el)}`);
  }, true);
  window.addEventListener("hashchange", () => note("page", location.hash));
  window.addEventListener("error", (e) => {
    if (e.target && e.target !== window) { // a script, style or picture that could not be loaded (not a thrown error)
      if (/\/api\/books\/\d+\/cover/.test(e.target.getAttribute?.("src") || "")) return; // a book with no cover: covers.js shows a stand-in, nothing broke
      note("error", `could not load ${(e.target.src || e.target.href || e.target.tagName || "").toString().split("/").slice(-2).join("/")}`);
      return;
    }
    const where = `${(e.filename || "").split("/").pop()}:${e.lineno}`;
    const frame = String(e.error?.stack || "").split("\n").slice(0, 3).map((l) => l.trim().split("/").pop()).join(" < ");
    // "Script error." with no file is what a browser says when it hides the details (a script from another site, or an add-on or
    // a translation tool in the browser): say so, and on which page, since the cause is then not in NovelCheck's own code.
    note("error", e.message === "Script error." && !e.filename ? `Script error: the browser hid the details (an add-on or a script from elsewhere) on ${location.hash || "/"}` : `${e.message} (${where})${frame ? " " + frame : ""}`);
  }, true);
  window.addEventListener("unhandledrejection", (e) => note("error", `promise: ${e.reason?.message || e.reason}`));
  note("page", `opened ${location.hash || "/"}`);
  watchRedraws();
}

// watchRedraws notes when a big part of the page is drawn again (which part, and how far down the page was),
// so a report shows a page that "refreshes" by itself, and after which tap.
function watchRedraws() {
  const view = document.getElementById("view");
  if (!view || !("MutationObserver" in window)) return;
  const name = (el) => {
    for (let e = el; e && e !== document.body; e = e.parentElement) {
      if (e.id) return "#" + e.id;
    }
    return "the page";
  };
  let last = "", lastAt = 0, pageAt = Date.now();
  window.addEventListener("hashchange", () => (pageAt = Date.now())); // going to another page draws it: not news
  new MutationObserver((records) => {
    for (const r of records) {
      const big = [...r.removedNodes].some((n) => n.nodeType === 1 && n.querySelectorAll("*").length >= 15);
      if (!big || r.target.closest?.("dialog")) continue;
      const what = r.target === view ? "the whole page" : name(r.target);
      if (r.target === view && Date.now() - pageAt < 3000) continue;
      if (what === last && Date.now() - lastAt < 1000) continue;
      last = what;
      lastAt = Date.now();
      note("redraw", `${what} drawn again (scrolled ${Math.round(window.scrollY)} px down)`);
    }
  }).observe(view, { childList: true, subtree: true });
}
