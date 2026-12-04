"use client";

import { useMemo, useState } from "react";
import { toast } from "sonner";

import { handle } from "@/api/client";
import {
  examSurveyParticipantAdd,
  examSurveyRemind,
  useExamSurveyParticipantList,
} from "@/api/openapi-client/exam-protocols";
import {
  ExamSurvey,
  ExamSurveyStatus,
  ProfileReference,
} from "@/api/openapi-schema";
import { MemberPicker } from "@/components/access/manage/MemberPicker";
import { MemberBadge } from "@/components/member/MemberBadge/MemberBadge";
import { ModalDrawer } from "@/components/site/Modaldrawer/Modaldrawer";
import { Unready } from "@/components/site/Unready";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { AddIcon } from "@/components/ui/icons/Add";
import {
  MemberRemoveIcon,
  MemberRestoreIcon,
} from "@/components/ui/icons/Members";
import { Input } from "@/components/ui/input";
import { fill, formatDateTime } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { Box, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { useDisclosure } from "@/utils/useDisclosure";

import { ParticipantRow } from "./ParticipantRow";

type Filter = "all" | "incomplete" | "complete";

type Props = {
  survey: ExamSurvey;
  onChange: () => void;
};

export function ParticipantList({ survey, onChange }: Props) {
  const t = useTranslation();
  const p = t.examProtocols.participants;
  const { data, error, mutate } = useExamSurveyParticipantList(survey.id);
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const add = useDisclosure();
  const closed = survey.status === ExamSurveyStatus.closed;

  const visible = useMemo(() => {
    const q = query.trim().toLowerCase();
    return (data?.participants ?? []).filter((x) => {
      if (filter === "complete" && !x.complete) return false;
      if (filter === "incomplete" && x.complete) return false;
      if (!q) return true;
      return (
        x.profile.name.toLowerCase().includes(q) ||
        x.profile.handle.toLowerCase().includes(q) ||
        !!x.first_name?.toLowerCase().includes(q)
      );
    });
  }, [data, query, filter]);

  if (!data) return <Unready error={error} />;

  async function refresh() {
    await mutate();
    onChange();
  }

  async function onRemind() {
    await handle(
      async () => {
        const res = await examSurveyRemind(survey.id);
        toast.success(fill(p.remindSent, { count: res.sent }));
      },
      { cleanup: refresh },
    );
  }

  async function onRestore(profile: ProfileReference) {
    await handle(
      async () => {
        await examSurveyParticipantAdd(survey.id, { handle: profile.handle });
      },
      { cleanup: refresh },
    );
  }

  return (
    <LStack gap="3" w="full" pt="2">
      <WStack flexWrap="wrap" gap="2">
        <HStack gap="2" flexWrap="wrap">
          <Input
            size="sm"
            maxW="64"
            placeholder={p.search}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
          {(["all", "incomplete", "complete"] as const).map((f) => (
            <Button
              key={f}
              size="xs"
              variant={filter === f ? "solid" : "ghost"}
              onClick={() => setFilter(f)}
            >
              {f === "all"
                ? p.filterAll
                : f === "incomplete"
                  ? p.filterIncomplete
                  : p.filterComplete}
            </Button>
          ))}
        </HStack>
        <HStack gap="2" flexWrap="wrap">
          {!closed && (
            <Button
              size="sm"
              variant="outline"
              onClick={onRemind}
              title={p.remindHelp}
            >
              {p.remind}
            </Button>
          )}
          <Button size="sm" variant="subtle" onClick={add.onOpen}>
            <AddIcon /> {p.add}
          </Button>
        </HStack>
      </WStack>

      {survey.last_reminded_at && (
        <styled.p fontSize="xs" color="fg.subtle">
          {fill(p.lastReminded, {
            date: formatDateTime(survey.last_reminded_at),
          })}
        </styled.p>
      )}

      {visible.length === 0 ? (
        <styled.p color="fg.subtle">{p.empty}</styled.p>
      ) : (
        <LStack gap="2" w="full">
          {visible.map((x) => (
            <ParticipantRow
              key={x.profile.id}
              survey={survey}
              participant={x}
              onChange={refresh}
            />
          ))}
        </LStack>
      )}

      {data.excluded.length > 0 && (
        <LStack
          gap="2"
          w="full"
          mt="4"
          p="3"
          borderWidth="thin"
          borderStyle="dashed"
          borderColor="border.default"
          borderRadius="l2"
          bg="bg.muted"
          data-testid="exam-excluded"
        >
          <HStack gap="2">
            <MemberRemoveIcon w="4" h="4" color="fg.muted" />
            <styled.h3 fontSize="sm" fontWeight="semibold" color="fg.muted">
              {p.excluded}
            </styled.h3>
            <Badge size="sm" variant="subtle">
              {data.excluded.length}
            </Badge>
          </HStack>
          {data.excluded.map((profile) => (
            <WStack
              key={profile.id}
              gap="2"
              w="full"
              px="3"
              py="2"
              bg="bg.default"
              borderRadius="l2"
              flexWrap="wrap"
            >
              <Box minW="0" opacity="7">
                <MemberBadge
                  profile={profile}
                  size="sm"
                  name="full-horizontal"
                />
              </Box>
              <Button
                size="xs"
                variant="subtle"
                colorPalette="green"
                onClick={() => onRestore(profile)}
              >
                <MemberRestoreIcon />
                {p.restore}
              </Button>
            </WStack>
          ))}
        </LStack>
      )}

      <AddParticipantDialog
        surveyID={survey.id}
        isOpen={add.isOpen}
        onClose={add.onClose}
        onAdded={refresh}
      />
    </LStack>
  );
}

function AddParticipantDialog({
  surveyID,
  isOpen,
  onClose,
  onAdded,
}: {
  surveyID: string;
  isOpen: boolean;
  onClose: () => void;
  onAdded: () => Promise<void>;
}) {
  const t = useTranslation();
  const p = t.examProtocols.participants;
  const [handleName, setHandleName] = useState("");
  const [busy, setBusy] = useState(false);

  async function onAdd() {
    if (!handleName) return;
    setBusy(true);
    await handle(
      async () => {
        await examSurveyParticipantAdd(surveyID, { handle: handleName });
        await onAdded();
        onClose();
      },
      { cleanup: async () => setBusy(false) },
    );
  }

  return (
    <ModalDrawer isOpen={isOpen} onClose={onClose} title={p.addTitle}>
      {isOpen && (
        <LStack gap="4" w="full">
          <MemberPicker onChange={setHandleName} />
          <HStack justify="end" w="full" gap="2">
            <Button variant="ghost" onClick={onClose}>
              {t.common.cancel}
            </Button>
            <Button onClick={onAdd} loading={busy} disabled={!handleName}>
              {p.add}
            </Button>
          </HStack>
        </LStack>
      )}
    </ModalDrawer>
  );
}
