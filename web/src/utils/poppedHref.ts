let poppedHref: string | null = null;

// Has to load with the root providers: React renders the previous page right
// after the router's own listener, so one added later would be too late.
if (typeof window !== "undefined") {
  window.addEventListener("popstate", () => {
    poppedHref = window.location.href;
  });
}

export function getPoppedHref() {
  return poppedHref;
}

export function clearPoppedHref() {
  poppedHref = null;
}
