// Live ISBN barcode scanning with the phone camera (Check a book). Uses the
// browser's own BarcodeDetector where it exists (Chrome on Android) and the
// bundled ZXing library everywhere else (iPhone). Needs the https address.
import { esc } from "./ui.js";

let zxingLoad = null;
function loadZXing() {
  zxingLoad ??= new Promise((resolve, reject) => {
    if (window.ZXing) return resolve(window.ZXing);
    const s = document.createElement("script");
    s.src = "/vendor/zxing.min.js";
    s.onload = () => resolve(window.ZXing);
    s.onerror = () => {
      zxingLoad = null;
      reject(new Error("The barcode scanner couldn't load."));
    };
    document.head.append(s);
  });
  return zxingLoad;
}

// liveBlocker says why live scanning can't start here ("" if it can).
export function liveBlocker() {
  if (!window.isSecureContext) return "Live scanning needs NovelCheck's secure https:// address (Admin → E-readers & Delivery → Remote access). You can still take a photo.";
  if (!navigator.mediaDevices?.getUserMedia) return "This browser can't use the camera for live scanning. You can still take a photo.";
  return "";
}

const isISBN = (v) => /^97[89]\d{10}$/.test(v || "");

// cameraError explains why the camera didn't start (HTML).
export function cameraError(err) {
  switch (err?.name) {
    case "NotAllowedError":
    case "SecurityError":
      return "Camera access was blocked. Allow the camera for NovelCheck in the browser's settings, or close this and take a photo instead.";
    case "NotFoundError":
    case "OverconstrainedError":
      return "No camera was found. Close this and choose a photo instead.";
    case "NotReadableError":
      return "The camera is busy in another app. Close that app and try again.";
    default:
      return `${esc(err?.message || "The camera couldn't start.")} Close this and take a photo instead.`;
  }
}

const KEY = "nc:camera"; // the camera chosen on this phone
const saved = () => { try { return localStorage.getItem(KEY) || ""; } catch { return ""; } };
const remember = (id) => { try { localStorage.setItem(KEY, id); } catch { /* private mode: it just asks again next time */ } };
const WIDE = /ultra|wide|0\.5/i;
const back = { video: { facingMode: "environment" } };

// backCameras lists the phone's back cameras with the main one first. Browsers often hand over the ultra-wide one for
// "the back camera"; it comes last here, and the person can still pick it with Switch camera.
async function backCameras() {
  const all = (await navigator.mediaDevices.enumerateDevices()).filter((d) => d.kind === "videoinput");
  const rear = all.filter((d) => !/front|user|selfie/i.test(d.label));
  const pool = rear.length ? rear : all;
  return [...pool.filter((d) => !WIDE.test(d.label)), ...pool.filter((d) => WIDE.test(d.label))];
}

// startCamera shows the main back camera in video and calls onCode with every ISBN it reads. cam.ready settles once
// the camera runs (or fails); cam.stop() turns it off, even before it has started; cam.devices lists the back cameras
// and cam.switch() moves to the next one (remembered for next time).
function startCamera(video, onCode) {
  const cam = { stopped: false, release: null, gen: 0, devices: [], index: 0, stop() {
    this.stopped = true;
    this.release?.();
  }, async switch() {
    if (cam.devices.length < 2 || cam.stopped) return;
    cam.index = (cam.index + 1) % cam.devices.length;
    remember(cam.devices[cam.index].deviceId);
    cam.release?.();
    await run(forDevice(cam.devices[cam.index]));
  } };
  const forDevice = (d) => ({ video: { deviceId: { exact: d.deviceId } } });
  const run = async (constraints) => {
    const gen = ++cam.gen;
    const live = () => !cam.stopped && gen === cam.gen;
    const native = "BarcodeDetector" in window && (await window.BarcodeDetector.getSupportedFormats?.())?.includes("ean_13");
    if (native) {
      const stream = await navigator.mediaDevices.getUserMedia(constraints);
      cam.release = () => stream.getTracks().forEach((t) => t.stop());
      if (!live()) return cam.release();
      video.srcObject = stream;
      await video.play();
      const detector = new window.BarcodeDetector({ formats: ["ean_13"] });
      const tick = async () => {
        if (!live()) return;
        const codes = await detector.detect(video).catch(() => []);
        const hit = codes.map((c) => c.rawValue).find(isISBN);
        if (hit) onCode(hit);
        setTimeout(tick, 200);
      };
      tick();
    } else {
      const ZXing = await loadZXing();
      const hints = new Map([[ZXing.DecodeHintType.POSSIBLE_FORMATS, [ZXing.BarcodeFormat.EAN_13]]]);
      const reader = new ZXing.BrowserMultiFormatReader(hints);
      cam.release = () => reader.reset();
      if (!live()) return cam.release();
      await reader.decodeFromConstraints(constraints, video, (res) => {
        const text = res?.getText();
        if (isISBN(text) && live()) onCode(text);
      });
    }
  };
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  const named = async () => {
    const list = await backCameras().catch(() => []);
    return list.some((d) => d.deviceId) && (await navigator.mediaDevices.enumerateDevices()).some((d) => d.kind === "videoinput" && d.label) ? list : null;
  };
  cam.ready = (async () => {
    // Camera names only show once the camera was allowed. If they are not known yet, open the camera once to learn them,
    // close it, and give the phone a moment before opening the right one (opening it twice at once can run out of memory).
    let list = await named();
    if (!list) {
      const probe = await navigator.mediaDevices.getUserMedia(back);
      probe.getTracks().forEach((t) => t.stop());
      await sleep(600);
      list = await backCameras().catch(() => []);
    }
    cam.devices = list;
    const i = cam.devices.findIndex((d) => d.deviceId && d.deviceId === saved());
    cam.index = Math.max(i, 0);
    const want = cam.devices[cam.index];
    if (cam.stopped) return;
    const open = () => run(want?.deviceId ? forDevice(want) : back);
    try {
      await open().catch(async (err) => {
        if (err?.name === "NotAllowedError" || err?.name === "SecurityError") throw err;
        cam.release?.();
        await sleep(800); // a busy or low-memory camera often works a moment later
        await open();
      });
    } catch (err) {
      if (!want || err?.name === "NotAllowedError" || err?.name === "SecurityError") throw err;
      await run(back); // that camera is gone: the browser's own choice
    }
  })();
  return cam;
}

// switchButton adds "Switch camera" to box once the camera runs and there is more than one back camera.
export async function switchButton(cam, box) {
  await cam.ready.catch(() => null);
  if (cam.devices.length < 2 || cam.stopped) return;
  box.querySelector("[data-switch]")?.remove();
  const b = document.createElement("button");
  b.type = "button";
  b.dataset.switch = "1";
  b.className = "btn-ghost w-full py-1 text-sm";
  b.textContent = "Wrong camera? Switch camera";
  b.onclick = () => cam.switch().catch(() => {});
  box.append(b);
}

// scanLive shows the camera in dlg and resolves with an ISBN-13, or "" when
// the person closes it.
export async function scanLive(dlg) {
  let cam = null;
  let done;
  const result = new Promise((r) => (done = r));
  const finish = (isbn) => {
    cam?.stop();
    if (dlg.open) dlg.close();
    done(isbn);
  };
  dlg.innerHTML = `<div class="space-y-3 p-4">
    <div class="flex items-center justify-between gap-3"><h2 class="font-semibold">Point the camera at the barcode</h2>
      <button data-close class="btn-ghost px-2 text-xl" aria-label="Close">✕</button></div>
    <video class="w-full rounded-lg bg-black" playsinline muted></video>
    <p data-msg class="text-sm text-slate-400">Hold the barcode on the back of the book steady, about a hand's width away.</p></div>`;
  dlg.onclick = (e) => {
    if (e.target === dlg || e.target.closest("[data-close]")) finish("");
  };
  dlg.oncancel = () => finish("");
  dlg.showModal();
  const msg = dlg.querySelector("[data-msg]");
  cam = startCamera(dlg.querySelector("video"), finish);
  switchButton(cam, dlg.firstElementChild);
  try {
    await cam.ready;
  } catch (err) {
    cam.stop();
    msg.className = "text-sm text-rose-300";
    msg.innerHTML = cameraError(err);
  }
  return result;
}

// scanContinuous keeps the camera on in video and calls onISBN for each
// book held up to it (the same barcode again only after a few seconds).
// It returns the camera: await cam.ready for errors, cam.stop() to finish.
export function scanContinuous(video, onISBN) {
  let last = "";
  let lastAt = 0;
  return startCamera(video, (isbn) => {
    const now = Date.now();
    if (isbn === last && now - lastAt < 4000) return;
    last = isbn;
    lastAt = now;
    onISBN(isbn);
  });
}
