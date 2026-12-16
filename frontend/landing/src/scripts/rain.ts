// Hero canvas, after the brand artwork: every column is a slowly falling stream of short bars separated by
// small gaps. Inside the Λ mask the bars are bright and dense, so the mark appears woven from data; outside
// they are faint and sparse. The mark "develops" over ~2s, and the cursor pushes columns aside.

const canvas = document.querySelector<HTMLCanvasElement>("[data-rain]");
const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;

type Seg = { y: number; len: number; lit: number; shade: number };
type Col = { x: number; speed: number; segs: Seg[]; span: number; off: number };

if (canvas) {
  const ctx = canvas.getContext("2d")!;
  const maskCanvas = document.createElement("canvas");
  const mctx = maskCanvas.getContext("2d", { willReadFrequently: true })!;
  let w = 0, h = 0, mask = new Uint8ClampedArray(0), mw = 0, mh = 0;
  let cols: Col[] = [];
  let mouse = { x: -9999, y: -9999 };
  let visible = true, raf = 0;
  const start = performance.now();
  const SCALE = 4;
  let GAP = 8, BAR = 5;

  function buildMask() {
    mw = Math.ceil(w / SCALE); mh = Math.ceil(h / SCALE);
    maskCanvas.width = mw; maskCanvas.height = mh;
    mctx.clearRect(0, 0, mw, mh);
    const narrow = w < 900;
    // A Λ drawn as a filled polygon: apex (cx, top), legs reaching below the bottom edge.
    const lambda = (cx: number, top: number, spread: number, thick: number, shade: number) => {
      const bottom = mh * 1.1;
      mctx.fillStyle = `rgb(${shade},${shade},${shade})`;
      mctx.beginPath();
      mctx.moveTo(cx - spread, bottom);
      mctx.lineTo(cx - thick * 0.55, top);
      mctx.lineTo(cx + thick * 0.55, top);
      mctx.lineTo(cx + spread, bottom);
      mctx.lineTo(cx + spread - thick * 1.25, bottom);
      mctx.lineTo(cx, top + thick * 2.1);
      mctx.lineTo(cx - spread + thick * 1.25, bottom);
      mctx.closePath();
      mctx.fill();
    };
    if (narrow) {
      lambda(mw * 0.5, mh * 0.1, mh * 0.42, mh * 0.13, 140);
    } else {
      lambda(mw * 0.56, mh * 0.3, mh * 0.62, mh * 0.2, 110); // dim, behind
      lambda(mw * 0.86, -mh * 0.02, mh * 0.78, mh * 0.2, 255); // bright, front
    }
    mask = mctx.getImageData(0, 0, mw, mh).data;
  }

  const sample = (x: number, y: number) => {
    const mx = Math.min(mw - 1, Math.max(0, (x / SCALE) | 0));
    const my = Math.min(mh - 1, Math.max(0, (y / SCALE) | 0));
    return mask[(my * mw + mx) * 4] / 255;
  };

  function resize() {
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const r = canvas!.getBoundingClientRect();
    w = r.width; h = r.height;
    canvas!.width = Math.round(w * dpr); canvas!.height = Math.round(h * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    GAP = w < 600 ? 7 : 8; BAR = GAP - 3;
    buildMask();
    cols = [];
    for (let x = 0; x < w; x += GAP) {
      // A column is a repeating tape of segments; `off` scrolls it downward.
      const segs: Seg[] = [];
      let y = 0;
      const span = h + 200;
      while (y < span) {
        const len = 6 + Math.random() * 34;
        segs.push({ y, len, lit: Math.random(), shade: Math.random() });
        y += len + 3 + Math.random() * 3;
      }
      cols.push({ x, speed: 0.15 + Math.random() * 0.45, segs, span: y, off: Math.random() * y });
    }
  }

  function frame(now: number) {
    const t = (now - start) / 1000;
    const form = reduce ? 1 : Math.min(1, Math.max(0, (t - 0.2) / 2));
    const ease = 1 - Math.pow(1 - form, 3);
    ctx.clearRect(0, 0, w, h);
    for (const c of cols) {
      if (!reduce) c.off = (c.off + c.speed) % c.span;
      const ddx = c.x - mouse.x;
      let push = 0;
      if (Math.abs(ddx) < 160) {
        const d = Math.hypot(ddx, (h * 0.5 - mouse.y) * 0.25);
        push = Math.max(0, 1 - d / 160) * 22 * Math.sign(ddx || 1);
      }
      for (const s of c.segs) {
        let y = s.y + c.off;
        if (y > c.span - 100) y -= c.span;
        if (y + s.len < 0 || y > h) continue;
        const m = sample(c.x, y + s.len / 2);
        let a: number, g: number;
        if (m > 0.05) {
          // inside the mark: almost every segment lit, brighter in the front Λ
          const on = s.lit < 0.9 ? 1 : 0.25;
          a = (0.08 + m * 0.88 * on) * ease + 0.04;
          g = Math.round(110 + m * 140 - s.shade * 40);
        } else {
          // background: sparse faint rain
          if (s.lit > 0.32) continue;
          a = 0.05 + s.shade * 0.09;
          g = 120;
        }
        // near the cursor the bars brighten a little as they part
        const near = push !== 0 ? Math.min(1, Math.abs(push) / 22) : 0;
        ctx.fillStyle = `rgba(${g},${g},${g},${Math.min(1, a + near * 0.15).toFixed(3)})`;
        ctx.fillRect(c.x + push * (1 - Math.abs(y - mouse.y) / h), y, BAR, s.len);
      }
    }
    if (!reduce && visible) raf = requestAnimationFrame(frame);
  }

  resize();
  let rt = 0;
  addEventListener("resize", () => {
    clearTimeout(rt);
    rt = window.setTimeout(() => { resize(); if (reduce) frame(performance.now()); }, 150);
  });
  const host = canvas.parentElement!;
  host.addEventListener("pointermove", (e) => {
    const r = canvas!.getBoundingClientRect();
    mouse = { x: e.clientX - r.left, y: e.clientY - r.top };
  });
  host.addEventListener("pointerleave", () => { mouse = { x: -9999, y: -9999 }; });
  new IntersectionObserver(([e]) => {
    visible = e.isIntersecting;
    cancelAnimationFrame(raf);
    if (visible && !reduce) raf = requestAnimationFrame(frame);
  }).observe(canvas);
  if (reduce) frame(performance.now());
}
