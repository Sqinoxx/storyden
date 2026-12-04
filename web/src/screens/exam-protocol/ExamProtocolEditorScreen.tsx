"use client";

import { useRouter } from "next/navigation";
import { useRef, useState } from "react";
import { toast } from "sonner";

import { handle } from "@/api/client";
import {
  useExamProtocolConfigGet,
  useExamProtocolListSelf,
  useExamSurveyGet,
} from "@/api/openapi-client/exam-protocols";
import {
  ExamField,
  ExamProtocol,
  ExamSubject,
  ExamSurvey,
  ExamSurveyStatus,
} from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { ExamProtocolForm } from "@/components/exam-protocol/ExamProtocolForm";
import { SaveIndicator } from "@/components/exam-protocol/SaveIndicator";
import {
  SubjectStatusBadge,
  SubjectStatusDot,
} from "@/components/exam-protocol/SubjectStatusBadge";
import { useProtocolAutosave } from "@/components/exam-protocol/useProtocolAutosave";
import { Unready } from "@/components/site/Unready";
import * as Alert from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Heading } from "@/components/ui/heading";
import { ArrowLeftIcon } from "@/components/ui/icons/Arrow";
import { WarningIcon } from "@/components/ui/icons/Warning";
import { LinkButton } from "@/components/ui/link-button";
import { fieldLabel, missingFields } from "@/lib/exam-protocol/draft";
import { fill, formatDateTime } from "@/lib/exam-protocol/format";
import { nextPendingSubject } from "@/lib/exam-protocol/navigation";
import { useTranslation } from "@/lib/i18n";
import {
  CardBox,
  HStack,
  LStack,
  WStack,
  Wrap,
  styled,
} from "@/styled-system/jsx";

type Props = {
  surveyID: string;
  subjectID: string;
};

export function ExamProtocolEditorScreen({ surveyID, subjectID }: Props) {
  const t = useTranslation();
  const session = useSession();
  const {
    data: survey,
    error,
    mutate: mutateSurvey,
  } = useExamSurveyGet(surveyID);
  const { data: config, error: configError } = useExamProtocolConfigGet();
  const {
    data: own,
    error: ownError,
    mutate: mutateOwn,
  } = useExamProtocolListSelf(surveyID, {
    swr: { revalidateOnFocus: false },
  });

  if (!survey || !config || !own) {
    return <Unready error={error ?? configError ?? ownError} />;
  }

  const subject = survey.subjects.find((s) => s.id === subjectID);
  if (!subject) {
    return <Unready error={new Error(t.examProtocols.pickSubject)} />;
  }

  const protocol = own.protocols.find((p) => p.subject_id === subjectID);

  function onSaved(p: ExamProtocol) {
    void mutateOwn(
      (current) =>
        current && {
          ...current,
          protocols: [
            ...current.protocols.filter((x) => x.subject_id !== p.subject_id),
            p,
          ],
        },
      { revalidate: false },
    );
  }

  return (
    <Editor
      key={subjectID}
      accountID={session?.id}
      survey={survey}
      subject={subject}
      fields={config.fields}
      initial={protocol}
      onSaved={onSaved}
      onStatusChange={() => void mutateSurvey()}
    />
  );
}

function Editor({
  accountID,
  survey,
  subject,
  fields,
  initial,
  onSaved,
  onStatusChange,
}: {
  accountID?: string;
  survey: ExamSurvey;
  subject: ExamSubject;
  fields: ExamField[];
  initial?: ExamProtocol;
  onSaved: (p: ExamProtocol) => void;
  onStatusChange: () => void;
}) {
  const t = useTranslation();
  const e = t.examProtocols;
  const router = useRouter();
  const closed = survey.status === ExamSurveyStatus.closed;
  const readOnly = closed || !survey.viewer.participant;
  const [showMissing, setShowMissing] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [withdrawn, setWithdrawn] = useState(false);
  const lastStatus = useRef(initial?.status);

  function labels(ids: string[]) {
    return fields
      .filter((f) => ids.includes(f.id))
      .map(fieldLabel)
      .join(", ");
  }

  function handleSaved(p: ExamProtocol) {
    const before = lastStatus.current;
    lastStatus.current = p.status;
    if (before === "submitted" && p.status !== "submitted") {
      setWithdrawn(true);
      toast.warning(fill(e.withdrawn, { fields: labels(p.missing) }));
    } else if (p.status === "submitted") {
      setWithdrawn(false);
    }
    if (before !== p.status) onStatusChange();
    onSaved(p);
  }

  const {
    draft,
    setDraft,
    protocol,
    state,
    submit,
    keepMine,
    pendingBackup,
    restoreBackup,
    discardBackup,
  } = useProtocolAutosave({
    accountID,
    surveyID: survey.id,
    subjectID: subject.id,
    initial,
    readOnly,
    onSaved: handleSaved,
    onRestored: () => toast.info(e.restored),
  });

  const missing = missingFields(draft, fields);
  const status = protocol?.status ?? "open";
  const submitted = status === "submitted";
  const statuses = new Map(
    survey.viewer.statuses.map((s) => [s.subject_id, s.status]),
  );
  if (protocol) statuses.set(subject.id, protocol.status);
  const next = readOnly
    ? undefined
    : nextPendingSubject(survey.subjects, statuses, subject.id);
  const nextHref = next && `/gedankenprotokolle/${survey.id}/${next.id}`;

  async function onSubmit() {
    setShowMissing(true);
    if (missing.length > 0) {
      toast.error(
        fill(e.missing, { fields: missing.map(fieldLabel).join(", ") }),
      );
      document
        .querySelector(`[data-field="${missing[0]?.id}"]`)
        ?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }

    setSubmitting(true);
    await handle(
      async () => {
        await submit();
        toast.success(
          e.submitted,
          next && nextHref
            ? {
                action: {
                  label: fill(e.nextSubject, { subject: next.name }),
                  onClick: () => router.push(nextHref),
                },
              }
            : undefined,
        );
      },
      { cleanup: async () => setSubmitting(false) },
    );
  }

  return (
    <LStack gap="4" w="full" maxW="breakpoint-md" mx="auto">
      <LinkButton
        href={`/gedankenprotokolle/${survey.id}`}
        size="xs"
        variant="ghost"
      >
        <ArrowLeftIcon /> {e.back}
      </LinkButton>

      <WStack alignItems="start" flexWrap="wrap" gap="2">
        <LStack gap="1">
          <styled.p color="fg.muted" fontSize="sm">
            {survey.title}
          </styled.p>
          <HStack gap="2">
            <Heading size="lg">{subject.name}</Heading>
            <SubjectStatusBadge status={status} />
          </HStack>
        </LStack>
      </WStack>

      {survey.subjects.length > 1 && (
        <Wrap gap="2" data-testid="exam-subject-nav">
          {survey.subjects.map((s) => (
            <LinkButton
              key={s.id}
              size="xs"
              variant={s.id === subject.id ? "solid" : "outline"}
              href={`/gedankenprotokolle/${survey.id}/${s.id}`}
            >
              {s.name}
              <SubjectStatusDot status={statuses.get(s.id) ?? "open"} />
            </LinkButton>
          ))}
        </Wrap>
      )}

      {closed && (
        <Alert.Root>
          <Alert.Content>
            <Alert.Description>{e.surveyClosed}</Alert.Description>
          </Alert.Content>
        </Alert.Root>
      )}

      {state === "conflict" && (
        <Alert.Root colorPalette="red">
          <Alert.Icon asChild>
            <WarningIcon />
          </Alert.Icon>
          <Alert.Content>
            <Alert.Description>{e.conflict}</Alert.Description>
          </Alert.Content>
          <HStack gap="2" flexWrap="wrap">
            <Button
              size="xs"
              variant="outline"
              onClick={() => void handle(keepMine)}
            >
              {e.keepMine}
            </Button>
            <Button size="xs" variant="ghost" onClick={() => location.reload()}>
              {e.reload}
            </Button>
          </HStack>
        </Alert.Root>
      )}

      {pendingBackup && (
        <Alert.Root colorPalette="orange" data-testid="exam-backup-prompt">
          <Alert.Icon asChild>
            <WarningIcon />
          </Alert.Icon>
          <Alert.Content>
            <Alert.Description>
              {fill(e.backupFound, {
                date: formatDateTime(
                  new Date(pendingBackup.savedAt).toISOString(),
                ),
              })}
            </Alert.Description>
          </Alert.Content>
          <HStack gap="2" flexWrap="wrap">
            <Button size="xs" variant="outline" onClick={restoreBackup}>
              {e.restore}
            </Button>
            <Button size="xs" variant="ghost" onClick={discardBackup}>
              {e.discard}
            </Button>
          </HStack>
        </Alert.Root>
      )}

      <CardBox w="full">
        <ExamProtocolForm
          surveyID={survey.id}
          subjectID={subject.id}
          fields={fields}
          draft={draft}
          setDraft={setDraft}
          readOnly={readOnly || state === "conflict"}
          showMissing={showMissing}
        />
      </CardBox>

      {!readOnly && (
        <WStack
          position="sticky"
          bottom="0"
          py="3"
          bg="bg.default"
          borderTopWidth="thin"
          borderColor="border.subtle"
          flexWrap="wrap"
          gap="2"
        >
          <SubmitHint
            missing={missing.map(fieldLabel).join(", ")}
            submitted={submitted}
            withdrawn={withdrawn}
            showMissing={showMissing}
          />
          <HStack gap="2" flexWrap="wrap">
            <SaveIndicator state={state} />
            {submitted && nextHref && next && (
              <LinkButton size="sm" variant="outline" href={nextHref}>
                {fill(e.nextSubject, { subject: next.name })}
              </LinkButton>
            )}
            <Button
              onClick={onSubmit}
              loading={submitting}
              disabled={state === "conflict"}
            >
              {submitted || withdrawn ? e.resubmit : e.submit}
            </Button>
          </HStack>
        </WStack>
      )}
    </LStack>
  );
}

function SubmitHint({
  missing,
  submitted,
  withdrawn,
  showMissing,
}: {
  missing: string;
  submitted: boolean;
  withdrawn: boolean;
  showMissing: boolean;
}) {
  const t = useTranslation();
  const e = t.examProtocols;

  const [kind, text] = !missing
    ? submitted
      ? (["submitted", e.submittedHint] as const)
      : (["none", ""] as const)
    : submitted
      ? ([
          "withdraw-warning",
          fill(e.withdrawWarning, { fields: missing }),
        ] as const)
      : withdrawn
        ? (["withdrawn", fill(e.withdrawn, { fields: missing })] as const)
        : (["missing", fill(e.missing, { fields: missing })] as const);

  const color =
    kind === "withdraw-warning" || kind === "withdrawn"
      ? "fg.warning"
      : kind === "missing" && showMissing
        ? "fg.error"
        : "fg.muted";

  return (
    <styled.p
      fontSize="sm"
      color={color}
      fontWeight={color === "fg.warning" ? "medium" : undefined}
      data-testid="exam-submit-hint"
      data-kind={kind}
    >
      {text}
    </styled.p>
  );
}
