import { useRef } from "react";

import { PublicProfileList } from "@/api/openapi-schema";
import { MemberBadge } from "@/components/member/MemberBadge/MemberBadge";
import { isDeletedAccount } from "@/components/member/MemberBadge/isDeleted";
import { EmptyState } from "@/components/site/EmptyState";
import { Timestamp } from "@/components/site/Timestamp";
import * as Table from "@/components/ui/table";
import { useTranslation } from "@/lib/i18n";
import { Box, HStack, LStack, VStack, styled } from "@/styled-system/jsx";
import { useFlipReflow } from "@/utils/useFlipReflow";

type Props = {
  profiles: PublicProfileList;
  hideDeleted?: boolean;
};

export function MemberList({ profiles, hideDeleted }: Props) {
  const t = useTranslation();

  const visibleProfiles = hideDeleted
    ? profiles.filter((p) => !isDeletedAccount(p))
    : profiles;

  const rowsRef = useRef<HTMLTableSectionElement>(null);
  const cardsRef = useRef<HTMLDivElement>(null);
  const keys = visibleProfiles.map((p) => p.id);
  useFlipReflow(rowsRef, keys);
  useFlipReflow(cardsRef, keys);

  if (visibleProfiles.length === 0) {
    return <EmptyState>{t.members.noMembers}</EmptyState>;
  }

  return (
    <>
      {/* Desktop Table View */}
      <Box w="full" display={{ base: "none", lg: "block" }}>
        <Table.Root size="sm">
          <Table.Head>
            <Table.Row>
              <Table.Cell>{t.members.member}</Table.Cell>
              <Table.Cell>{t.members.invitedBy}</Table.Cell>
              <Table.Cell>{t.members.likes}</Table.Cell>
              <Table.Cell textAlign="right">{t.members.joined}</Table.Cell>
            </Table.Row>
          </Table.Head>

          <Table.Body ref={rowsRef} className="stagger-rows">
            {visibleProfiles.map((profile) => {
              const isBanned = Boolean(profile.deletedAt);

              return (
                <Table.Row key={profile.id}>
                  <Table.Cell py="1" opacity={isBanned ? "5" : "full"}>
                    <MemberBadge profile={profile} name="full-vertical" />
                  </Table.Cell>

                  <Table.Cell>
                    {profile.invited_by ? (
                      <MemberBadge profile={profile.invited_by} name="handle" />
                    ) : (
                      <styled.p color="fg.subtle" fontStyle="italic">
                        n/a
                      </styled.p>
                    )}
                  </Table.Cell>

                  <Table.Cell>{profile.like_score}</Table.Cell>

                  <Table.Cell>
                    <LStack gap="1" alignItems="end">
                      <Timestamp created={profile.createdAt} large />
                      {isBanned && (
                        <styled.p color="fg.destructive">
                          {t.profile.suspended}{" "}
                          <Timestamp created={profile.deletedAt!} large />
                        </styled.p>
                      )}
                    </LStack>
                  </Table.Cell>
                </Table.Row>
              );
            })}
          </Table.Body>
        </Table.Root>
      </Box>

      {/* Mobile Card View */}
      <VStack
        ref={cardsRef}
        className="stagger-rows"
        position="relative"
        w="full"
        gap="3"
        display={{ base: "flex", lg: "none" }}
      >
        {visibleProfiles.map((profile) => {
          const isBanned = Boolean(profile.deletedAt);

          return (
            <Box
              w="full"
              key={profile.id}
              borderWidth="thin"
              borderRadius="lg"
              p="4"
              opacity={isBanned ? "5" : "full"}
              width="full"
            >
              <VStack gap="4" alignItems="stretch">
                <MemberBadge profile={profile} name="full-vertical" />

                <VStack alignItems="stretch">
                  <HStack justifyContent="space-between" gap="2">
                    <styled.span
                      color="fg.subtle"
                      fontSize="sm"
                      fontWeight="medium"
                    >
                      {t.members.joined}
                    </styled.span>
                    <Timestamp created={profile.createdAt} large />
                  </HStack>

                  <HStack justifyContent="space-between" gap="2">
                    <styled.span
                      color="fg.subtle"
                      fontSize="sm"
                      fontWeight="medium"
                    >
                      {t.members.likes}
                    </styled.span>
                    <styled.span fontSize="sm">
                      {profile.like_score}
                    </styled.span>
                  </HStack>

                  <HStack justifyContent="space-between" gap="2">
                    <styled.span
                      color="fg.subtle"
                      fontSize="sm"
                      fontWeight="medium"
                    >
                      {t.members.invitedBy}
                    </styled.span>
                    <Box>
                      {profile.invited_by ? (
                        <MemberBadge
                          profile={profile.invited_by}
                          name="handle"
                        />
                      ) : (
                        <styled.span
                          color="fg.subtle"
                          fontStyle="italic"
                          fontSize="sm"
                        >
                          n/a
                        </styled.span>
                      )}
                    </Box>
                  </HStack>

                  {isBanned && (
                    <Box
                      mt="1"
                      p="2"
                      bg="bg.error"
                      borderRadius="md"
                      borderWidth="thin"
                      borderColor="border.error"
                    >
                      <styled.p
                        color="fg.error"
                        fontSize="sm"
                        fontWeight="medium"
                      >
                        {t.profile.suspended}{" "}
                        <Timestamp created={profile.deletedAt!} large />
                      </styled.p>
                    </Box>
                  )}
                </VStack>
              </VStack>
            </Box>
          );
        })}
      </VStack>
    </>
  );
}
