export const originAwareMotion = {
  transformOrigin: "var(--transform-origin)",
  _open: {
    animation: "originIn 0.16s cubic-bezier(0.25, 0.8, 0.25, 1)",
  },
  _closed: {
    animation: "originOut 0.1s cubic-bezier(0.4, 0, 0.6, 1)",
  },
  _motionReduce: {
    _open: { animation: "fadeIn 0.15s ease-out" },
    _closed: { animation: "fadeOut 0.1s ease-out" },
  },
} as const;
