import { useEffect, useState } from "react";

export function useSustained(active: boolean, ms: number) {
  const [sustained, setSustained] = useState(false);

  useEffect(() => {
    if (!active) {
      setSustained(false);
      return;
    }
    const timeout = setTimeout(() => setSustained(true), ms);
    return () => clearTimeout(timeout);
  }, [active, ms]);

  return active && sustained;
}
