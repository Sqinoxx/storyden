import { Draft, isSameDraft } from "./draft";

export type Backup = {
  draft: Draft;
  baseRevision: number;
  savedAt: number;
};

export type Restore =
  | { kind: "none" }
  | { kind: "auto"; draft: Draft }
  | { kind: "prompt"; backup: Backup };

const PREFIX = "storyden:exam-protocol:";
const MAX_AGE_MS = 1000 * 60 * 60 * 24 * 60;

export function backupKey(
  accountID: string,
  surveyID: string,
  subjectID: string,
) {
  return `${PREFIX}${accountID}:${surveyID}:${subjectID}`;
}

export function parseBackup(
  raw: string | null,
  now: number,
): Backup | undefined {
  if (!raw) return undefined;
  try {
    const b = JSON.parse(raw) as Partial<Backup>;
    if (
      typeof b.baseRevision !== "number" ||
      typeof b.savedAt !== "number" ||
      typeof b.draft?.examiner !== "string" ||
      typeof b.draft.answers !== "object" ||
      b.draft.answers === null
    ) {
      return undefined;
    }
    if (now - b.savedAt > MAX_AGE_MS) return undefined;
    return b as Backup;
  } catch {
    return undefined;
  }
}

export function decideRestore(
  backup: Backup | undefined,
  server: Draft,
  serverRevision: number,
): Restore {
  if (!backup || isSameDraft(backup.draft, server)) return { kind: "none" };
  if (backup.baseRevision === serverRevision) {
    return { kind: "auto", draft: backup.draft };
  }
  return { kind: "prompt", backup };
}

function storage() {
  try {
    return typeof window === "undefined" ? undefined : window.localStorage;
  } catch {
    return undefined;
  }
}

export function readBackup(key: string): Backup | undefined {
  return parseBackup(storage()?.getItem(key) ?? null, Date.now());
}

export function writeBackup(key: string, draft: Draft, baseRevision: number) {
  try {
    storage()?.setItem(
      key,
      JSON.stringify({
        draft,
        baseRevision,
        savedAt: Date.now(),
      } satisfies Backup),
    );
  } catch {}
}

export function clearBackup(key: string) {
  try {
    storage()?.removeItem(key);
  } catch {}
}
