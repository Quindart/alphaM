// Page-wide effects: split headline, reveal on scroll, progress bar, nav state, cursor glow & spotlight,
// magnetic buttons, 3D stage driven by scroll + pointer, sticky feature switching, process line,
// ticker flashes, generated mini charts and the typed AI chat demo.

const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
const fine = matchMedia("(pointer: fine)").matches;
const $ = <T extends Element = HTMLElement>(s: string, r: ParentNode = document) => r.querySelector<T>(s);
const $$ = <T extends Element = HTMLElement>(s: string, r: ParentNode = document) => Array.from(r.querySelectorAll<T>(s));
const clamp = (v: number, a = 0, b = 1) => Math.min(b, Math.max(a, v));
const root = document.documentElement;

/* ---------- split headline into words ---------- */
for (const el of $$("[data-split]")) {
  const words = (el.textContent ?? "").trim().split(/\s+/);
  el.setAttribute("aria-label", words.join(" "));
  el.innerHTML = words.map((w, i) => `<span class="w" aria-hidden="true"><span style="--i:${i}">${w}</span></span>`).join(" ");
  requestAnimationFrame(() => setTimeout(() => el.classList.add("in"), 80));
}

/* ---------- reveal ---------- */
const io = new IntersectionObserver((entries) => {
  for (const e of entries) if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
}, { rootMargin: "0px 0px -10% 0px" });
$$(".reveal").forEach((el) => io.observe(el));

/* ---------- scroll-linked state (one rAF per frame) ---------- */
const nav = $("[data-nav]");
const stage = $("[data-stage] .stage");
const process = $("[data-process]");
const processItems = $$("[data-process] li");
let ticking = false;

function onScroll() {
  const max = root.scrollHeight - innerHeight;
  root.style.setProperty("--scroll", String(max > 0 ? scrollY / max : 0));
  nav?.classList.toggle("scrolled", scrollY > 24);

  if (stage) {
    const r = stage.getBoundingClientRect();
    // 0 when the stage top enters the viewport bottom, 1 when it reaches 25% from the top
    const p = clamp((innerHeight - r.top) / (innerHeight * 0.75));
    stage.style.setProperty("--p", reduce ? "1" : p.toFixed(3));
  }
  if (process) {
    const r = process.getBoundingClientRect();
    const pp = clamp((innerHeight * 0.75 - r.top) / (r.height * 0.6));
    process.style.setProperty("--pp", pp.toFixed(3));
    processItems.forEach((li, i) => li.classList.toggle("lit", pp >= (i + 0.2) / processItems.length));
  }
  ticking = false;
}
addEventListener("scroll", () => { if (!ticking) { ticking = true; requestAnimationFrame(onScroll); } }, { passive: true });
onScroll();

/* ---------- active nav link ---------- */
const links = $$<HTMLAnchorElement>(".nav nav a");
const navIO = new IntersectionObserver((entries) => {
  for (const e of entries) {
    if (!e.isIntersecting) continue;
    links.forEach((a) => a.classList.toggle("active", a.getAttribute("href") === `#${e.target.id}`));
  }
}, { rootMargin: "-45% 0px -50% 0px" });
links.forEach((a) => { const t = $(a.getAttribute("href")!); if (t) navIO.observe(t); });

/* ---------- pointer: glow, global tilt vars, spotlights, magnetic ---------- */
if (fine && !reduce) {
  const glow = $(".cursor-glow");
  let px = 0, py = 0, gx = innerWidth / 2, gy = innerHeight / 2;
  addEventListener("pointermove", (e) => {
    px = e.clientX; py = e.clientY;
    root.style.setProperty("--mx", ((px / innerWidth) * 2 - 1).toFixed(3));
    root.style.setProperty("--my", ((py / innerHeight) * 2 - 1).toFixed(3));
  }, { passive: true });
  const follow = () => {
    gx += (px - gx) * 0.12; gy += (py - gy) * 0.12;
    glow?.style.setProperty("--cx", `${gx}px`); glow?.style.setProperty("--cy", `${gy}px`);
    requestAnimationFrame(follow);
  };
  follow();

  for (const el of $$(".spot")) {
    el.addEventListener("pointermove", (e) => {
      const r = el.getBoundingClientRect();
      el.style.setProperty("--sx", `${e.clientX - r.left}px`);
      el.style.setProperty("--sy", `${e.clientY - r.top}px`);
    });
  }

  for (const el of $$(".magnetic")) {
    el.addEventListener("pointermove", (e) => {
      const r = el.getBoundingClientRect();
      el.style.setProperty("--tx", `${(e.clientX - r.left - r.width / 2) * 0.25}px`);
      el.style.setProperty("--ty", `${(e.clientY - r.top - r.height / 2) * 0.35}px`);
    });
    el.addEventListener("pointerleave", () => { el.style.setProperty("--tx", "0px"); el.style.setProperty("--ty", "0px"); });
  }
}

/* ---------- candles in the 3D chart panel ---------- */
const candleSvg = $<SVGSVGElement>("[data-candles]");
if (candleSvg) {
  const NS = "http://www.w3.org/2000/svg";
  let price = 118, seed = 7;
  const rnd = () => { seed = (seed * 9301 + 49297) % 233280; return seed / 233280; }; // deterministic
  const data = Array.from({ length: 34 }, (_, i) => {
    const drift = i > 24 ? 0.9 : i > 14 ? 0.05 : 0.25;
    const o = price, c = o + (rnd() - 0.45 + drift * 0.6) * 2.2;
    const hi = Math.max(o, c) + rnd() * 1.4, lo = Math.min(o, c) - rnd() * 1.4;
    price = c;
    return { o, c, hi, lo, v: 0.3 + rnd() * (i > 28 ? 1 : 0.5) };
  });
  const min = Math.min(...data.map((d) => d.lo)), max = Math.max(...data.map((d) => d.hi));
  const y = (v: number) => 8 + (1 - (v - min) / (max - min)) * 110;
  const step = 296 / data.length;
  data.forEach((d, i) => {
    const x = 4 + i * step + step / 2, up = d.c >= d.o, col = up ? "#22c55e" : "#ef4444";
    const g = document.createElementNS(NS, "g");
    g.style.opacity = "0";
    g.style.transition = `opacity .4s ${i * 30}ms`;
    const wick = document.createElementNS(NS, "line");
    Object.entries({ x1: x, x2: x, y1: y(d.hi), y2: y(d.lo), stroke: col, class: "wick" }).forEach(([k, v]) => wick.setAttribute(k, String(v)));
    const body = document.createElementNS(NS, "rect");
    Object.entries({ x: x - step * 0.32, width: step * 0.64, y: y(Math.max(d.o, d.c)), height: Math.max(1, Math.abs(y(d.o) - y(d.c))), fill: col, class: "body" }).forEach(([k, v]) => body.setAttribute(k, String(v)));
    const vol = document.createElementNS(NS, "rect");
    Object.entries({ x: x - step * 0.32, width: step * 0.64, y: 150 - d.v * 22, height: d.v * 22, fill: "#2c2c2c" }).forEach(([k, v]) => vol.setAttribute(k, String(v)));
    g.append(vol, wick, body);
    candleSvg.append(g);
  });
  new IntersectionObserver(([e], o) => {
    if (!e.isIntersecting) return;
    candleSvg.querySelectorAll("g").forEach((g) => (g.style.opacity = "1"));
    o.disconnect();
  }, { threshold: 0.3 }).observe(candleSvg);
}

/* ---------- sticky features ---------- */
const visual = $("[data-visual]");
const features = $$("[data-feature]");
const featIO = new IntersectionObserver((entries) => {
  for (const e of entries) {
    if (!e.isIntersecting) continue;
    const i = (e.target as HTMLElement).dataset.feature!;
    features.forEach((f) => f.classList.toggle("active", f === e.target));
    visual?.setAttribute("data-visual", i);
    if (i === "1") countUp();
  }
}, { rootMargin: "-45% 0px -45% 0px" });
features.forEach((f) => featIO.observe(f));
features[0]?.classList.add("active");

function countUp() {
  const el = $<HTMLElement>("[data-count]");
  if (!el) return;
  const target = Number(el.dataset.count);
  const t0 = performance.now();
  const tick = (now: number) => {
    const k = clamp((now - t0) / 1200);
    el.textContent = String(Math.round(target * (1 - Math.pow(1 - k, 3))));
    if (k < 1) requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
}

// heatmap tiles: sectors with drifting illustrative flows
const heat = $("[data-heat]");
if (heat) {
  const sectors = ["Ngân hàng", "Chứng khoán", "Bất động sản", "Thép", "Bán lẻ", "Công nghệ", "Dầu khí", "Hóa chất", "Điện", "Thủy sản", "Xây dựng", "Cảng biển"];
  const tiles = sectors.map((s) => {
    const d = document.createElement("div");
    d.innerHTML = `<b>${s}</b><span></span>`;
    heat.append(d);
    return d;
  });
  tiles[0].style.gridColumn = "span 2"; tiles[0].style.gridRow = "span 2";
  tiles[2].style.gridColumn = "span 2";
  const paint = () => tiles.forEach((d) => {
    const v = (Math.random() - 0.42) * 4;
    d.style.setProperty("--c", v >= 0 ? "#22c55e" : "#ef4444");
    d.style.setProperty("--a", String(clamp(Math.abs(v) / 4, 0.12, 0.75)));
    d.querySelector("span")!.textContent = `${v >= 0 ? "+" : "−"}${Math.abs(v).toFixed(2)}%`;
  });
  paint();
  if (!reduce) setInterval(() => { if (visual?.getAttribute("data-visual") === "0") paint(); }, 2200);
}

// journal equity bars
const bars = $("[data-bars]");
if (bars) {
  let s = 3;
  for (let i = 0; i < 40; i++) {
    s = (s * 16807) % 2147483647;
    const v = (s / 2147483647 - 0.4) * 2;
    const b = document.createElement("i");
    b.style.setProperty("--i", String(i));
    b.style.setProperty("--h", `${clamp(Math.abs(v), 0.08) * 100}%`);
    if (v >= 0) b.className = "pos";
    bars.append(b);
  }
}

/* ---------- ticker price flashes ---------- */
if (!reduce) {
  const pxs = $$<HTMLElement>("[data-ticker] .px");
  setInterval(() => {
    const el = pxs[(Math.random() * pxs.length) | 0];
    const v = Number(el.dataset.px);
    const nv = Math.round((v + (Math.random() - 0.5) * v * 0.004) * 10) / 10;
    el.dataset.px = String(nv);
    el.textContent = nv.toLocaleString("vi-VN", { minimumFractionDigits: 1, maximumFractionDigits: 2 });
    const cls = nv >= v ? "flash-up" : "flash-down";
    el.classList.add(cls);
    setTimeout(() => el.classList.remove(cls), 600);
  }, 450);
}

/* ---------- typed AI chat ---------- */
const chat = $("[data-chat]");
if (chat) {
  const [q, a] = $$<HTMLElement>("[data-type]", chat);
  const tools = $("[data-tools]", chat)!;
  const sleep = (ms: number) => new Promise((r) => setTimeout(r, reduce ? 0 : ms));
  const type = async (el: HTMLElement, speed: number) => {
    const text = el.dataset.type ?? "";
    if (reduce) { el.textContent = text; return; }
    el.classList.add("typing");
    for (let i = 1; i <= text.length; i++) { el.textContent = text.slice(0, i); await sleep(speed); }
    el.classList.remove("typing");
  };
  let played = false;
  new IntersectionObserver(async ([e]) => {
    if (!e.isIntersecting || played) return;
    played = true;
    await sleep(300);
    await type(q, 28);
    await sleep(350);
    chat.classList.add("bot-on");
    await sleep(1400);
    tools.textContent = "Đã dùng 2 công cụ · 1,4s";
    chat.classList.add("tools-done");
    await type(a, 18);
    await sleep(200);
    chat.classList.add("chart-on");
  }, { threshold: 0.5 }).observe(chat);
}
