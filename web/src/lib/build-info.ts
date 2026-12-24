export type BuildInfo = {
  number: string;
  commit?: string;
  date?: string;
};

export function formatBuildInfo(info: BuildInfo | undefined): string | undefined {
  if (!info) {
    return undefined;
  }

  return ["Build " + info.number, info.commit, info.date]
    .filter(Boolean)
    .join(" · ");
}

export function serverBuildInfo(): BuildInfo | undefined {
  const number = process.env["BUILD_NUMBER"];
  if (!number) {
    return undefined;
  }

  return {
    number,
    commit: process.env["BUILD_COMMIT"] || undefined,
    date: process.env["BUILD_DATE"] || undefined,
  };
}

export function readBuildInfo(): BuildInfo | undefined {
  if (typeof window !== "undefined") {
    return (window as any).__storyden__?.build;
  }

  return serverBuildInfo();
}
