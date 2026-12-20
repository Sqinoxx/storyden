const TARGET_SELECTOR = "[data-favourites-target]";
const DURATION = 620;
const SAMPLES = 32;
const SVG_NS = "http://www.w3.org/2000/svg";
const HEART_PATH =
  "M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z";

type Point = { x: number; y: number };

function isVisible(rect: DOMRect) {
  return (
    rect.width > 0 &&
    rect.bottom > 0 &&
    rect.right > 0 &&
    rect.top < window.innerHeight &&
    rect.left < window.innerWidth
  );
}

function centre(rect: DOMRect): Point {
  return { x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 };
}

function cubic(p0: Point, p1: Point, p2: Point, p3: Point, t: number): Point {
  const u = 1 - t;
  const a = u * u * u;
  const b = 3 * u * u * t;
  const c = 3 * u * t * t;
  const d = t * t * t;
  return {
    x: a * p0.x + b * p1.x + c * p2.x + d * p3.x,
    y: a * p0.y + b * p1.y + c * p2.y + d * p3.y,
  };
}

function fastSlowFast(t: number) {
  return t - (0.55 * Math.sin(2 * Math.PI * t)) / (2 * Math.PI);
}

function controlPoints(start: Point, end: Point): [Point, Point] {
  const dx = end.x - start.x;
  const dy = end.y - start.y;
  const distance = Math.hypot(dx, dy);
  const side = Math.abs(dx) < 8 ? 1 : -Math.sign(dx);
  const lift = Math.min(distance * 0.35, window.innerHeight * 0.25);
  const swing = Math.min(distance * 0.22, window.innerWidth * 0.18);
  const minY = 8;

  const c1 = {
    x: start.x + side * swing,
    y: start.y + dy * 0.35,
  };
  const c2 = {
    x: end.x + side * swing * 0.6,
    y: Math.max(end.y - lift, minY),
  };
  return [c1, c2];
}

function createHeart(size: number) {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("width", String(size));
  svg.setAttribute("height", String(size));
  svg.setAttribute("fill", "currentColor");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "2");
  svg.setAttribute("stroke-linejoin", "round");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS(SVG_NS, "path");
  path.setAttribute("d", HEART_PATH);
  svg.appendChild(path);

  Object.assign(svg.style, {
    position: "fixed",
    left: "0",
    top: "0",
    zIndex: "var(--z-index-toast)",
    pointerEvents: "none",
    color: "var(--colors-fg-error)",
    willChange: "transform, opacity",
  });
  return svg;
}

export function flyToFavourites(from: Element | null) {
  if (!from || typeof window === "undefined") return;
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

  const target = document.querySelector<HTMLElement>(TARGET_SELECTOR);
  if (!target) return;

  const targetRect = target.getBoundingClientRect();
  const sourceRect = from.getBoundingClientRect();
  if (!isVisible(targetRect) || !isVisible(sourceRect)) return;

  const icon = from.querySelector("svg");
  const size = icon?.getBoundingClientRect().width || 20;
  const half = size / 2;

  const start = centre(icon?.getBoundingClientRect() ?? sourceRect);
  const end = centre(targetRect);
  const [c1, c2] = controlPoints(start, end);

  const keyframes: Keyframe[] = [];
  for (let i = 0; i <= SAMPLES; i++) {
    const u = i / SAMPLES;
    const p = cubic(start, c1, c2, end, fastSlowFast(u));
    const scale = 1 + 0.35 * Math.sin(Math.PI * Math.min(u * 1.4, 1)) - 0.55 * u * u;
    keyframes.push({
      offset: u,
      transform: `translate(${p.x - half}px, ${p.y - half}px) scale(${scale})`,
      opacity: u > 0.85 ? (1 - u) / 0.15 : 1,
    });
  }

  const heart = createHeart(size);
  document.body.appendChild(heart);

  const flight = heart.animate(keyframes, {
    duration: DURATION,
    easing: "linear",
    fill: "forwards",
  });

  const cleanup = () => heart.remove();
  flight.onfinish = () => {
    cleanup();
    target.animate(
      [
        { transform: "scale(1)" },
        { transform: "scale(1.12)", color: "var(--colors-fg-error)" },
        { transform: "scale(1)" },
      ],
      { duration: 280, easing: "ease-out" },
    );
  };
  flight.oncancel = cleanup;
}
