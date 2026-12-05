"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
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
  ExamSubjectStatus,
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
import { AccessIcon } from "@/components/ui/icons/Access";
import { ArrowLeftIcon, ArrowRightIcon } from "@/components/ui/icons/Arrow";
import { SendIcon } from "@/components/ui/icons/Send";
import { WarningIcon } from "@/components/ui/icons/Warning";
import { LinkButton } from "@/components/ui/link-button";
import { fieldLabel, missingFields } from "@/lib/exam-protocol/draft";
import { fill, formatDateTime } from "@/lib/exam-protocol/format";
import { nextPendingSubject } from "@/lib/exam-protocol/navigation";
import { useTranslation } from "@/lib/i18n";
import { css } from "@/styled-system/css";
import { Box, HStack, LStack, styled } from "@/styled-system/jsx";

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
    return summarise(
      fields.filter((f) => ids.includes(f.id)).map(fieldLabel),
      e.moreFields,
    );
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
        fill(e.missing, {
          fields: summarise(missing.map(fieldLabel), e.moreFields),
        }),
      );
      if (missing[0]) focusField(missing[0].id);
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

  const required = fields.filter((f) => f.required);
  const filled = new Set(
    required.filter((f) => !missing.includes(f)).map((f) => f.id),
  );
  const awaitingSubmit = !submitted || withdrawn;

  return (
    <LStack
      gap="4"
      w="full"
      maxW="breakpoint-md"
      mx="auto"
      css={{
        "&:has([data-exam-form] textarea:focus) [data-testid=exam-submit-bar]":
          { display: { base: "none", md: "flex" } },
      }}
    >
      <LStack gap="1" w="full" minW="0">
        <LinkButton
          href={`/gedankenprotokolle/${survey.id}`}
          size="xs"
          variant="ghost"
          maxW="full"
          ml="-2"
        >
          <ArrowLeftIcon />
          <styled.span truncate>{survey.title}</styled.span>
        </LinkButton>
        <HStack gap="2" flexWrap="wrap">
          <Heading size="xl" lineHeight="tight" overflowWrap="anywhere">
            {subject.name}
          </Heading>
          <SubjectStatusBadge status={status} />
        </HStack>
      </LStack>

      {closed && (
        <Alert.Root colorPalette="orange" data-testid="exam-closed-notice">
          <Alert.Icon asChild>
            <AccessIcon />
          </Alert.Icon>
          <Alert.Content>
            <Alert.Title>{e.surveyClosedTitle}</Alert.Title>
            <Alert.Description>{e.surveyClosed}</Alert.Description>
          </Alert.Content>
        </Alert.Root>
      )}

      {survey.subjects.length > 1 && (
        <SubjectNav
          surveyID={survey.id}
          subjects={survey.subjects}
          currentID={subject.id}
          statuses={statuses}
        />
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

      <Box
        w="full"
        pt={{ base: "2", md: "6" }}
        px={{ base: "0", md: "6" }}
        bg={{ base: "transparent", md: "bg.default" }}
        borderWidth={{ base: "none", md: "thin" }}
        borderColor="border.default"
        borderRadius={{ md: "lg" }}
        boxShadow={{ md: "sm" }}
      >
        <ExamProtocolForm
          surveyID={survey.id}
          subjectID={subject.id}
          fields={fields}
          draft={draft}
          setDraft={setDraft}
          readOnly={readOnly || state === "conflict"}
          showMissing={showMissing}
        />
      </Box>

      {!readOnly && (
        <LStack
          position="sticky"
          bottom={{
            base: "[calc(var(--spacing-32) + var(--spacing-safe-bottom))]",
            md: "4",
          }}
          mb={{ base: "8", md: "4" }}
          zIndex="docked"
          gap="3"
          w="full"
          pt="2.5"
          pb="3"
          px={{ base: "3", md: "4" }}
          bg="bg.default"
          borderColor="border.default"
          borderWidth="thin"
          borderRadius="lg"
          boxShadow="lg"
          data-testid="exam-submit-bar"
        >
          {required.length > 0 && (
            <RequiredMeter
              ids={required.map((f) => f.id)}
              filled={filled}
              showMissing={showMissing && awaitingSubmit}
            />
          )}
          <HStack gap="3" w="full" alignItems="center">
            <LStack gap="0.5" flex="1" minW="0">
              <SubmitHint
                missing={missing.length}
                missingNames={summarise(missing.map(fieldLabel), e.moreFields)}
                submitted={submitted}
                withdrawn={withdrawn}
                showMissing={showMissing}
                onJump={() => missing[0] && focusField(missing[0].id)}
              />
              <SaveIndicator state={state} />
            </LStack>
            <HStack gap="2" flexShrink="0">
              {awaitingSubmit ? (
                <Button
                  onClick={onSubmit}
                  loading={submitting}
                  disabled={state === "conflict"}
                >
                  <SendIcon />
                  {withdrawn ? e.resubmit : e.submit}
                </Button>
              ) : (
                nextHref &&
                next && (
                  <LinkButton href={nextHref} maxW={{ base: "48", md: "64" }}>
                    <styled.span truncate>
                      {fill(e.nextSubject, { subject: next.name })}
                    </styled.span>
                    <ArrowRightIcon />
                  </LinkButton>
                )
              )}
            </HStack>
          </HStack>
        </LStack>
      )}
    </LStack>
  );
}

function focusField(id: string) {
  const el = document.querySelector<HTMLElement>(`[data-field="${id}"]`);
  if (!el) return;
  el.scrollIntoView({ behavior: "smooth", block: "center" });
  el.querySelector<HTMLElement>("input, textarea, button")?.focus({
    preventScroll: true,
  });
}

const SUMMARY_LIMIT = 3;

function summarise(names: string[], more: string) {
  if (names.length <= SUMMARY_LIMIT + 1) return names.join(", ");
  return `${names.slice(0, SUMMARY_LIMIT).join(", ")} ${fill(more, {
    count: names.length - SUMMARY_LIMIT,
  })}`;
}

const segmentTone = {
  filled: css({ bg: "fg.success" }),
  open: css({ bg: "border.default" }),
  missing: css({ bg: "fg.error" }),
};

function RequiredMeter({
  ids,
  filled,
  showMissing,
}: {
  ids: string[];
  filled: Set<string>;
  showMissing: boolean;
}) {
  return (
    <HStack gap="1" w="full" aria-hidden="true" data-testid="exam-meter">
      {ids.map((id) => {
        const tone = filled.has(id)
          ? "filled"
          : showMissing
            ? "missing"
            : "open";
        return (
          <Box
            key={id}
            flex="1"
            h="1"
            borderRadius="full"
            className={segmentTone[tone]}
            data-segment={tone}
            transitionProperty="colors"
            transitionDuration="normal"
          />
        );
      })}
    </HStack>
  );
}

function SubmitHint({
  missing,
  missingNames,
  submitted,
  withdrawn,
  showMissing,
  onJump,
}: {
  missing: number;
  missingNames: string;
  submitted: boolean;
  withdrawn: boolean;
  showMissing: boolean;
  onJump: () => void;
}) {
  const t = useTranslation();
  const e = t.examProtocols;

  const kind =
    missing === 0
      ? submitted
        ? "submitted"
        : "none"
      : submitted
        ? "withdraw-warning"
        : withdrawn
          ? "withdrawn"
          : "missing";

  const remaining =
    missing === 1 ? e.remainingOne : fill(e.remainingMany, { count: missing });

  const [short, long] =
    kind === "submitted"
      ? [e.submittedShort, e.submittedHint]
      : kind === "none"
        ? [e.complete, e.complete]
        : kind === "missing"
          ? [remaining, fill(e.missing, { fields: missingNames })]
          : kind === "withdrawn"
            ? [
                fill(e.withdrawn, { fields: missingNames }),
                fill(e.withdrawn, { fields: missingNames }),
              ]
            : [
                fill(e.withdrawWarning, { fields: missingNames }),
                fill(e.withdrawWarning, { fields: missingNames }),
              ];

  const warning = kind === "withdraw-warning" || kind === "withdrawn";
  const color = warning
    ? "fg.warning"
    : kind === "missing" && showMissing
      ? "fg.error"
      : kind === "submitted"
        ? "fg.success"
        : "fg.default";

  const text = (
    <>
      <styled.span display={{ base: "inline", md: "none" }}>{short}</styled.span>
      <styled.span display={{ base: "none", md: "inline" }}>{long}</styled.span>
    </>
  );

  const shared = {
    fontSize: "sm",
    fontWeight: "medium",
    lineClamp: warning ? "3" : "2",
    color,
    textAlign: "left",
    "data-testid": "exam-submit-hint",
    "data-kind": kind,
  } as const;

  if (kind === "missing" || warning) {
    return (
      <styled.button
        type="button"
        {...shared}
        cursor="pointer"
        textDecoration="underline"
        textDecorationColor="border.default"
        textUnderlineOffset="2px"
        _hover={{ textDecorationColor: "current" }}
        _focusVisible={{
          outlineWidth: "medium",
          outlineStyle: "solid",
          outlineColor: "border.outline",
          borderRadius: "sm",
        }}
        onClick={onJump}
      >
        {text}
      </styled.button>
    );
  }

  return <styled.p {...shared}>{text}</styled.p>;
}

function SubjectNav({
  surveyID,
  subjects,
  currentID,
  statuses,
}: {
  surveyID: string;
  subjects: ExamSubject[];
  currentID: string;
  statuses: Map<string, ExamSubjectStatus>;
}) {
  const ref = useRef<HTMLDivElement>(null);

  const index = subjects.findIndex((s) => s.id === currentID);

  useEffect(() => {
    const nav = ref.current;
    const active = nav?.children[index];
    if (!nav || !(active instanceof HTMLElement)) return;
    nav.scrollLeft =
      active.offsetLeft - (nav.clientWidth - active.offsetWidth) / 2;
  }, [index]);

  return (
    <HStack
      ref={ref}
      gap="2"
      w="full"
      position="relative"
      flexWrap={{ base: "nowrap", md: "wrap" }}
      overflowX={{ base: "auto", md: "visible" }}
      scrollbar="hidden"
      data-testid="exam-subject-nav"
    >
      {subjects.map((s) => (
        <LinkButton
          key={s.id}
          size="sm"
          flexShrink="0"
          variant={s.id === currentID ? "solid" : "outline"}
          href={`/gedankenprotokolle/${surveyID}/${s.id}`}
        >
          {s.name}
          <SubjectStatusDot status={statuses.get(s.id) ?? "open"} />
        </LinkButton>
      ))}
    </HStack>
  );
}
