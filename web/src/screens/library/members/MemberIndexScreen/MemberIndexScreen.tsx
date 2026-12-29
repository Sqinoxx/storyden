"use client";

import { useSearchParams } from "next/navigation";

import { HideDeletedFilter } from "@/components/library/members/MemberFilters/HideDeletedFilter";
import { InvitedByFilter } from "@/components/library/members/MemberFilters/InvitedByFilter";
import { JoinedDateFilter } from "@/components/library/members/MemberFilters/JoinedDateFilter";
import { RoleFilter } from "@/components/library/members/MemberFilters/RoleFilter";
import { SemesterFilter } from "@/components/library/members/MemberFilters/SemesterFilter";
import { SortMenu } from "@/components/library/members/MemberFilters/SortMenu";
import { MemberList } from "@/components/library/members/MemberList";
import { MemberStats } from "@/components/library/members/MemberStats";
import { PaginationControls } from "@/components/site/PaginationControls/PaginationControls";
import { Unready } from "@/components/site/Unready";
import { useScrollRestoration } from "@/utils/useScrollRestoration";
import { Group } from "@/components/ui/group";
import { AdminIcon } from "@/components/ui/icons/Admin";
import { LinkButton } from "@/components/ui/link-button";
import { Flex, VStack } from "@/styled-system/jsx";

import { SearchInput } from "../SearchInput";

import { Props, useMemberIndexScreen } from "./useMemberIndexScreen";

export function MemberIndexScreen(props: Props) {
  const { ready, data, error, hideDeleted, page, goToPage } =
    useMemberIndexScreen(props);
  useScrollRestoration("members", ready);
  const searchParams = useSearchParams();
  const currentParams = Object.fromEntries(searchParams.entries());

  if (!ready) {
    return <Unready error={error} />;
  }

  return (
    <VStack>
      <MemberStats initialStats={props.initialStats} />

      <Group w="full">
        <SearchInput index="/m" initialQuery={props.query} />
        <HideDeletedFilter />
        {props.adminModeAvailable && (
          <LinkButton
            size="md"
            variant="subtle"
            bg="bg.warning"
            href="/m?mode=admin"
          >
            <AdminIcon />
          </LinkButton>
        )}
      </Group>

      <Flex
        w="full"
        gap="2"
        flexDir={{
          base: "column",
          md: "row",
        }}
      >
        <SemesterFilter />
        <RoleFilter />
        <InvitedByFilter />
        <JoinedDateFilter />
        <SortMenu />
      </Flex>

      <MemberList profiles={data.profiles} hideDeleted={hideDeleted} />

      <PaginationControls
        path="/m"
        params={currentParams}
        currentPage={page}
        totalPages={data.total_pages}
        pageSize={data.page_size}
        onClick={goToPage}
      />
    </VStack>
  );
}
