import { useCallback, useEffect, useRef, useState } from "react";

import { RequestError } from "@/api/common";
import {
  examProtocolSaveSelf,
  examProtocolSubmitSelf,
} from "@/api/openapi-client/exam-protocols";
import { ExamProtocol } from "@/api/openapi-schema";
import { getAPIAddress } from "@/config";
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
  surveyID: string;
  subjectID: string;
  initial?: ExamProtocol;
  readOnly: boolean;
  onSaved?: (p: ExamProtocol) => void;
};

export function useProtocolAutosave({
  surveyID,
  subjectID,
  initial,
  readOnly,
  onSaved,
}: Options) {
  const [draft, setDraftState] = useState<Draft>(() =>
    draftFromProtocol(initial),
  );
  const [protocol, setProtocol] = useState<ExamProtocol | undefined>(initial);
  const [state, setState] = useState<SaveState>(initial ? "saved" : "idle");

  const draftRef = useRef(draft);
  const version = useRef(0);
  const savedVersion = useRef(0);
  const revision = useRef(initial?.revision ?? 0);
  const inflight = useRef<Promise<void> | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const stopped = useRef(false);
  const onSavedRef = useRef(onSaved);
  onSavedRef.current = onSaved;

  const accept = useCallback((p: ExamProtocol, snapshot: number) => {
    revision.current = p.revision;
    savedVersion.current = Math.max(savedVersion.current, snapshot);
    setProtocol(p);
    onSavedRef.current?.(p);
  }, []);

  const fail = useCallback((e: unknown) => {
    if (e instanceof RequestError && e.status === 409) {
      stopped.current = true;
      setState("conflict");
      return;
    }
    setState("error");
  }, []);

  const flush = useCallback(async (): Promise<void> => {
    clearTimeout(timer.current);
    if (stopped.current) return;
    if (inflight.current) {
      await inflight.current;
      return flush();
    }
    if (savedVersion.current >= version.current) return;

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
    if (!stopped.current && version.current > savedVersion.current) {
      clearTimeout(timer.current);
      timer.current = setTimeout(
        () => void flush(),
        failed ? RETRY_MS : DEBOUNCE_MS,
      );
    }
  }, [surveyID, subjectID, accept, fail]);

  const setDraft = useCallback(
    (update: (d: Draft) => Draft) => {
      if (readOnly || stopped.current) return;
      const next = update(draftRef.current);
      draftRef.current = next;
      version.current++;
      setDraftState(next);
      setState("dirty");
      clearTimeout(timer.current);
      timer.current = setTimeout(() => void flush(), DEBOUNCE_MS);
    },
    [flush, readOnly],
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
      setState("saved");
      return p;
    } catch (e) {
      fail(e);
      throw e;
    }
  }, [surveyID, subjectID, accept, fail]);

  useEffect(() => {
    function onHide() {
      if (stopped.current || savedVersion.current >= version.current) return;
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

    window.addEventListener("pagehide", onHide);
    return () => {
      window.removeEventListener("pagehide", onHide);
      clearTimeout(timer.current);
      if (!stopped.current && savedVersion.current < version.current) {
        void flush();
      }
    };
  }, [surveyID, subjectID, flush]);

  return { draft, setDraft, protocol, state, submit, flush };
}
