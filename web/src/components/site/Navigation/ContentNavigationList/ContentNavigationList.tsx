"use client";

import { CategoryListOKResponse, NodeListResult, Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { CategoryList } from "@/components/category/CategoryList/CategoryList";
import { LStack, styled } from "@/styled-system/jsx";
import {
  canManageTags,
  hasPermission,
  isModeratorOrAdmin,
} from "@/utils/permissions";

import styles from "./ContentNavigationList.module.css";

import { AccessAnchor, useHasAccessPasses } from "../Anchors/Access";
import { CollectionsAnchor } from "../Anchors/Collections";
import { DriveAnchor, useHasDriveFolders } from "../Anchors/Drive";
import { LatestAnchor } from "../Anchors/Latest";
import { LinksAnchor } from "../Anchors/Link";
import {
  MarketplaceAnchor,
  MarketplaceSpotlight,
  useMarketplaceVisible,
} from "../Anchors/Marketplace";
import {
  ExamProtocolsAnchor,
  useExamProtocolsVisible,
} from "../Anchors/ExamProtocols";
import { MembersAnchor } from "../Anchors/Members";
import { RolesAnchor } from "../Anchors/Roles";
import { TagManagementAnchor, TagsAnchor } from "../Anchors/Tags";
import { DraftsSidebarSection } from "../DraftsSidebarSection/DraftsSidebarSection";
import { LibraryNavigationTree } from "../LibraryNavigationTree/LibraryNavigationTree";
import { useNavigation } from "../useNavigation";

type Props = {
  initialNodeList?: NodeListResult;
  initialCategoryList?: CategoryListOKResponse;
  hideMarketplace?: boolean;
};

export function ContentNavigationList(props: Props) {
  const { nodeSlug } = useNavigation();
  const session = useSession();
  const isStaff = isModeratorOrAdmin(session);
  const isAdmin = hasPermission(session, Permission.ADMINISTRATOR);
  const isTagManager = canManageTags(session);
  const hasDriveFolders = useHasDriveFolders();
  const hasAccessPasses = useHasAccessPasses();
  const marketplaceVisible = useMarketplaceVisible();
  const examProtocolsVisible = useExamProtocolsVisible();

  return (
    <styled.nav
      display="flex"
      flexDir="column"
      gap="4"
      height="full"
      width="full"
      minH="0"
      alignItems="start"
      justifyContent="space-between"
    >
      <LStack
        gap="1"
        overflowY="auto"
        className={styles["scrollArea"]}
        style={{
          scrollbarWidth: "thin",
          scrollbarColor: "var(--colors-bg-muted) transparent",
        }}
      >
        <styled.div
          w="full"
          pl={{ base: "0", md: "2" }}
          className={styles["scrollContent"]}
        >
          <LStack gap="1">
            <CategoryList initialCategoryList={props.initialCategoryList} />
            <styled.hr
              width="full"
              border="none"
              borderColor="border.subtle"
              my="1.5"
              style={{ borderTop: "1px solid", opacity: 0.15 }}
            />
            {isAdmin && (
              <LibraryNavigationTree
                initialNodeList={props.initialNodeList}
                currentNode={nodeSlug}
                visibility={["draft", "review", "unlisted", "published"]}
              />
            )}
            <DraftsSidebarSection />
          </LStack>
        </styled.div>
      </LStack>

      <LStack gap="1">
        {marketplaceVisible && !props.hideMarketplace && (
          <MarketplaceSpotlight placement="right">
            <MarketplaceAnchor />
          </MarketplaceSpotlight>
        )}
        <LatestAnchor />
        <CollectionsAnchor />
        {session && <TagsAnchor />}
        {hasDriveFolders && <DriveAnchor />}
        {hasAccessPasses && <AccessAnchor />}
        {examProtocolsVisible && <ExamProtocolsAnchor />}
        {isAdmin && <LinksAnchor />}
        {isStaff && (
          <>
            <MembersAnchor />
            <RolesAnchor />
          </>
        )}
        {isTagManager && <TagManagementAnchor />}
      </LStack>
    </styled.nav>
  );
}
