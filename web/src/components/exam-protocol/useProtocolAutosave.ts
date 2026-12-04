import { useCallback, useEffect, useRef, useState } from "react";

import { RequestError } from "@/api/common";
import {
  examProtocolListSelf,
  examProtocolSaveSelf,
  examProtocolSubmitSelf,
} from "@/api/openapi-client/exam-protocols";
import { ExamProtocol } from "@/api/openapi-schema";
import { getAPIAddress } from "@/config";
import {
  Backup,
  backupKey,
  clearBackup,
  decideRestore,
  readBackup,
  writeBackup,
} from "@/lib/exam-protocol/backup";
import {
  Draft,
  draftFromProtocol,
  toSaveBody,
} from "@/lib/exam-protocol/draft";

export type SaveState =
  | "idle"
  | "dirty"
  | "saving"
  | "saved"
  | "error"
  | "conflict";

const DEBOUNCE_MS = 1200;
const RETRY_MS = 5000;

type Options = {
  accountID?: string;
  surveyID: string;
  subjectID: string;
  initial?: ExamProtocol;
  readOnly: boolean;
  onSaved?: (p: ExamProtocol) => void;
  onRestored?: () => void;
};

export function useProtocolAutosave({
  accountID,
  surveyID,
  subjectID,
  initial,
  readOnly,
  onSaved,
  onRestored,
}: Options) {
  const [draft, setDraftState] = useState<Draft>(() =>
    draftFromProtocol(initial),
  );
  const [protocol, setProtocol] = useState<ExamProtocol | undefined>(initial);
  const [state, setStateValue] = useState<SaveState>(
    initial ? "saved" : "idle",
  );
  const [pendingBackup, setPendingBackup] = useState<Backup | undefined>();

  const key = accountID ? backupKey(accountID, surveyID, subjectID) : undefined;
  const stateRef = useRef(state);
  const draftRef = useRef(draft);
  const version = useRef(0);
  const savedVersion = useRef(0);
  const revision = useRef(initial?.revision ?? 0);
  const inflight = useRef<Promise<void> | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const stopped = useRef(false);
  const onSavedRef = useRef(onSaved);
  const onRestoredRef = useRef(onRestored);
  useEffect(() => {
    onSavedRef.current = onSaved;
    onRestoredRef.current = onRestored;
  });

  const setState = useCallback((s: SaveState) => {
    stateRef.current = s;
    setStateValue(s);
  }, []);

  const unsaved = useCallback(() => savedVersion.current < version.current, []);

  const accept = useCallback(
    (p: ExamProtocol, snapshot: number) => {
      revision.current = p.revision;
      savedVersion.current = Math.max(savedVersion.current, snapshot);
      if (key) {
        if (unsaved()) writeBackup(key, draftRef.current, p.revision);
        else clearBackup(key);
      }
      setProtocol(p);
      onSavedRef.current?.(p);
    },
    [key, unsaved],
  );

  const fail = useCallback(
    (e: unknown) => {
      if (e instanceof RequestError && e.status === 409) {
        stopped.current = true;
        setState("conflict");
        return;
      }
      setState("error");
    },
    [setState],
  );

  const flushRef = useRef<() => Promise<void>>(async () => {});
  const flush = useCallback(async (): Promise<void> => {
    clearTimeout(timer.current);
    while (inflight.current) await inflight.current;
    clearTimeout(timer.current);
    if (stopped.current || !unsaved()) return;

    const snapshot = version.current;
    let failed = false;
    setState("saving");

    inflight.current = (async () => {
      try {
        const p = await examProtocolSaveSelf(
          surveyID,
          subjectID,
          toSaveBody(draftRef.current, revision.current),
        );
        accept(p, snapshot);
        setState(version.current > snapshot ? "dirty" : "saved");
      } catch (e) {
        failed = true;
        fail(e);
      } finally {
        inflight.current = null;
      }
    })();

    await inflight.current;
    if (!stopped.current && unsaved()) {
      clearTimeout(timer.current);
      timer.current = setTimeout(
        () => void flushRef.current(),
        failed ? RETRY_MS : DEBOUNCE_MS,
      );
    }
  }, [surveyID, subjectID, accept, fail, setState, unsaved]);
  useEffect(() => {
    flushRef.current = flush;
  }, [flush]);

  const change = useCallback(
    (next: Draft) => {
      draftRef.current = next;
      version.current++;
      if (key) writeBackup(key, next, revision.current);
      setDraftState(next);
      setState("dirty");
      clearTimeout(timer.current);
      timer.current = setTimeout(() => void flush(), DEBOUNCE_MS);
    },
    [key, flush, setState],
  );

  const setDraft = useCallback(
    (update: (d: Draft) => Draft) => {
      if (readOnly || stopped.current) return;
      change(update(draftRef.current));
    },
    [change, readOnly],
  );

  const submit = useCallback(async () => {
    clearTimeout(timer.current);
    if (inflight.current) await inflight.current;
    if (stopped.current) return;

    const snapshot = version.current;
    setState("saving");
    try {
      const p = await examProtocolSubmitSelf(
        surveyID,
        subjectID,
        toSaveBody(draftRef.current, revision.current),
      );
      accept(p, snapshot);
      if (unsaved()) {
        setState("dirty");
        timer.current = setTimeout(() => void flush(), DEBOUNCE_MS);
      } else {
        setState("saved");
      }
      return p;
    } catch (e) {
      fail(e);
      throw e;
    }
  }, [surveyID, subjectID, accept, fail, flush, setState, unsaved]);

  const keepMine = useCallback(async () => {
    const { protocols } = await examProtocolListSelf(surveyID);
    const latest = protocols.find((p) => p.subject_id === subjectID);
    revision.current = latest?.revision ?? 0;
    stopped.current = false;
    change(draftRef.current);
    await flush();
  }, [surveyID, subjectID, change, flush]);

  const restoreBackup = useCallback(() => {
    if (!pendingBackup || readOnly) return;
    setPendingBackup(undefined);
    change(pendingBackup.draft);
  }, [pendingBackup, readOnly, change]);

  const discardBackup = useCallback(() => {
    setPendingBackup(undefined);
    if (key) clearBackup(key);
  }, [key]);

  const restoreChecked = useRef<string | undefined>(undefined);
  useEffect(() => {
    if (!key || restoreChecked.current === key) return;
    restoreChecked.current = key;
    if (readOnly) return;
    const decision = decideRestore(
      readBackup(key),
      draftFromProtocol(initial),
      initial?.revision ?? 0,
    );
    if (decision.kind === "auto") {
      change(decision.draft);
      onRestoredRef.current?.();
    } else if (decision.kind === "prompt") {
      setPendingBackup(decision.backup);
    } else {
      clearBackup(key);
    }
  }, [key, readOnly, initial, change]);

  useEffect(() => {
    function onHide() {
      if (stopped.current || !unsaved()) return;
      clearTimeout(timer.current);
      void fetch(
        `${getAPIAddress()}/api/exam-surveys/${surveyID}/protocols/self/${subjectID}`,
        {
          method: "PUT",
          credentials: "include",
          keepalive: true,
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(toSaveBody(draftRef.current, revision.current)),
        },
      ).catch(() => {});
    }

    function onBeforeUnload(e: BeforeUnloadEvent) {
      const s = stateRef.current;
      if (unsaved() && (s === "error" || s === "conflict")) {
        e.preventDefault();
      }
    }

    function onOnline() {
      if (stateRef.current === "error") void flush();
    }

    function onKeyDown(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
        e.preventDefault();
        void flush();
      }
    }

    window.addEventListener("pagehide", onHide);
    window.addEventListener("beforeunload", onBeforeUnload);
    window.addEventListener("online", onOnline);
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("pagehide", onHide);
      window.removeEventListener("beforeunload", onBeforeUnload);
      window.removeEventListener("online", onOnline);
      window.removeEventListener("keydown", onKeyDown);
      clearTimeout(timer.current);
      if (!stopped.current && unsaved()) {
        void flush();
      }
    };
  }, [surveyID, subjectID, flush, unsaved]);

  return {
    draft,
    setDraft,
    protocol,
    state,
    submit,
    flush,
    keepMine,
    pendingBackup,
    restoreBackup,
    discardBackup,
  };
}
