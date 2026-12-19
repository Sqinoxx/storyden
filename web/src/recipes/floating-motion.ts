export const originAwareMotion = {
  transformOrigin: "var(--transform-origin)",
  _open: {
    animation: "originIn 0.18s cubic-bezier(0.16, 1, 0.3, 1)",
  },
  _closed: {
    animation: "originOut 0.12s cubic-bezier(0.4, 0, 1, 1)",
  },
  _motionReduce: {
    _open: { animation: "fadeIn 0.15s ease-out" },
    _closed: { animation: "fadeOut 0.1s ease-out" },
  },
} as const;
