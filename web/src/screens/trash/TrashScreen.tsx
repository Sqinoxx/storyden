"use client";

import { parseAsInteger, parseAsStringLiteral, useQueryState } from "nuqs";
import { useState } from "react";

import { useTrashList } from "@/api/openapi-client/trash";
import {
  Account,
  Permission,
  TrashItem,
  TrashScopeQueryParameter,
} from "@/api/openapi-schema";
import { ChoiceChips } from "@/components/marketplace/ChoiceChips";
import { EmptyState } from "@/components/site/EmptyState";
import { PaginationControls } from "@/components/site/PaginationControls/PaginationControls";
import { Timestamp } from "@/components/site/Timestamp";
import { Unready } from "@/components/site/Unready";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Heading } from "@/components/ui/heading";
import { DeleteIcon } from "@/components/ui/icons/Delete";
import { RestoreIcon } from "@/components/ui/icons/Restore";
import { useTranslation } from "@/lib/i18n";
import { trashDaysLeft } from "@/lib/trash/trash";
import { useTrashRestore } from "@/lib/trash/useTrashRestore";
import { Box, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { hasPermission } from "@/utils/permissions";

const scopes = [
  TrashScopeQueryParameter.mine,
  TrashScopeQueryParameter.all,
] as const;

export function TrashScreen({ session }: { session: Account }) {
  const t = useTranslation();
  const [page] = useQueryState("page", parseAsInteger.withDefault(1));
  const [scope, setScope] = useQueryState(
    "scope",
    parseAsStringLiteral(scopes).withDefault(TrashScopeQueryParameter.mine),
  );

  const canSeeOthers = hasPermission(
    session,
    Permission.MANAGE_POSTS,
    Permission.MANAGE_LIBRARY,
    Permission.MANAGE_LISTINGS,
  );

  const { data, error } = useTrashList({ page: page.toString(), scope });

  return (
    <LStack gap="4">
      <LStack gap="1">
        <Heading>{t.trash.title}</Heading>
        <styled.p color="fg.muted" fontSize="sm">
          {t.trash.intro}
        </styled.p>
      </LStack>

      {canSeeOthers && (
        <ChoiceChips
          label={t.trash.scope}
          name="trash-scope"
          value={scope}
          onChange={(value) => {
            void setScope(value as TrashScopeQueryParameter);
          }}
          options={[
            { value: TrashScopeQueryParameter.mine, label: t.trash.scopeMine },
            { value: TrashScopeQueryParameter.all, label: t.trash.scopeAll },
          ]}
        />
      )}

      {!data ? (
        <Unready error={error} />
      ) : data.items.length === 0 ? (
        <EmptyState icon={<DeleteIcon />} hideContributionLabel w="full">
          <p>{t.trash.empty}</p>
        </EmptyState>
      ) : (
        <>
          <LStack as="ul" gap="2">
            {data.items.map((item) => (
              <TrashRow key={item.id} item={item} session={session} />
            ))}
          </LStack>
          <PaginationControls
            path="/trash"
            params={{ scope }}
            currentPage={data.current_page}
            totalPages={data.total_pages}
            pageSize={data.page_size}
          />
        </>
      )}
    </LStack>
  );
}

function TrashRow({ item, session }: { item: TrashItem; session: Account }) {
  const t = useTranslation();
  const { restore } = useTrashRestore();
  const [isRestoring, setRestoring] = useState(false);

  const days = trashDaysLeft(item.expires_at);
  const daysLeft =
    days === 1
      ? t.trash.dayLeft
      : t.trash.daysLeft.replace("{count}", days.toString());

  const isOwn =
    item.owner.id === session.id && item.deleted_by?.id === session.id;

  async function handleRestore() {
    setRestoring(true);
    try {
      await restore(item.id);
    } finally {
      setRestoring(false);
    }
  }

  return (
    <Box
      as="li"
      w="full"
      p="3"
      borderRadius="lg"
      borderWidth="thin"
      borderStyle="solid"
      borderColor="border.subtle"
      data-testid="trash-item"
    >
      <WStack alignItems="center" gap="3">
        <LStack gap="1" minW="0">
          <HStack gap="2" w="full" minW="0">
            <Badge size="sm" flexShrink="0">
              {t.trash.kinds[item.kind]}
            </Badge>
            <styled.span fontWeight="medium" truncate>
              {item.title || t.trash.untitled}
            </styled.span>
          </HStack>

          {item.description && (
            <styled.p color="fg.muted" fontSize="sm" lineClamp="2">
              {item.description}
            </styled.p>
          )}

          <HStack gap="2" flexWrap="wrap" color="fg.subtle" fontSize="xs">
            <span>
              {t.trash.deleted} <Timestamp created={item.deleted_at} />
            </span>
            {!isOwn && (
              <>
                <span>{t.trash.author.replace("{name}", item.owner.name)}</span>
                {item.deleted_by && (
                  <span>
                    {t.trash.deletedBy.replace("{name}", item.deleted_by.name)}
                  </span>
                )}
              </>
            )}
            <span>{daysLeft}</span>
          </HStack>
        </LStack>

        <Button
          type="button"
          size="sm"
          variant="subtle"
          flexShrink="0"
          loading={isRestoring}
          onClick={handleRestore}
        >
          <RestoreIcon />
          {t.trash.restore}
        </Button>
      </WStack>
    </Box>
  );
}
