"use client";

import { useParams } from "next/navigation";
import { Fragment } from "react";

import { useCategoryList } from "@/api/openapi-client/categories";
import { Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import {
  CategoryBreadcrumbs,
  useCategoryAncestors,
} from "@/components/category/CategoryBreadcrumbs";
import { Heading } from "@/components/ui/heading";
import { CardGrid, CardRows } from "@/components/ui/rich-card";
import { Bone, SkeletonHandoff, Words } from "@/components/ui/skeleton";
import { categoryColourCSS } from "@/lib/category/colours";
import {
  type CategoryTree,
  buildCategoryTree,
  isMemberPostableCategory,
} from "@/lib/category/tree";
import { useFeedConfig } from "@/lib/settings/feed-client";
import { css } from "@/styled-system/css";
import {
  Box,
  CardBox,
  HStack,
  LStack,
  VStack,
  WStack,
  styled,
} from "@/styled-system/jsx";
import { CardBox as cardBox, lstack } from "@/styled-system/patterns";
import { richCard } from "@/styled-system/recipes";
import { getAssetURL } from "@/utils/asset";
import { hasPermission } from "@/utils/permissions";

const width = {
  full: css({ w: "full" }),
  "11/12": css({ w: "11/12" }),
  "4/5": css({ w: "4/5" }),
  "3/4": css({ w: "3/4" }),
  "2/3": css({ w: "2/3" }),
  "3/5": css({ w: "3/5" }),
  "1/2": css({ w: "1/2" }),
  "2/5": css({ w: "2/5" }),
  "1/3": css({ w: "1/3" }),
  "1/4": css({ w: "1/4" }),
  "8": css({ w: "8" }),
  "12": css({ w: "12" }),
  "16": css({ w: "16" }),
  "20": css({ w: "20" }),
  "24": css({ w: "24" }),
  "28": css({ w: "28" }),
  "32": css({ w: "32" }),
  "36": css({ w: "36" }),
  "40": css({ w: "40" }),
  "48": css({ w: "48" }),
};

type Width = keyof typeof width;

const LINE_WIDTHS: Width[] = ["full", "11/12", "full", "4/5", "full", "2/3"];

function Text({ w }: { w: Width }) {
  return <Bone shape="text" className={width[w]} />;
}

function Lines({ count, last = "3/5" }: { count: number; last?: Width }) {
  return (
    <LStack gap="0" w="full">
      {Array.from({ length: count }, (_, i) => (
        <Text
          key={i}
          w={i === count - 1 ? last : LINE_WIDTHS[i % LINE_WIDTHS.length]!}
        />
      ))}
    </LStack>
  );
}

function BreadcrumbBones({ widths }: { widths: Width[] }) {
  return (
    <styled.div
      display="flex"
      alignItems="center"
      gap="1"
      flex="1"
      minW="0"
      fontSize="sm"
    >
      {widths.map((w, i) => (
        <Fragment key={i}>
          {i > 0 && <Box w="3.5" h="3.5" flexShrink="0" />}
          <Text w={w} />
        </Fragment>
      ))}
    </styled.div>
  );
}

function BylineBones({ handle = "20" }: { handle?: Width }) {
  return (
    <HStack gap="1.5" fontSize="sm" minW="0">
      <Bone shape="circle" h="5" w="5" />
      <Text w={handle} />
      <Text w="12" />
    </HStack>
  );
}

function ThreadCardBones({
  titleWidth,
  lines,
  hideCategoryBadge,
}: {
  titleWidth: Width;
  lines: number;
  hideCategoryBadge: boolean;
}) {
  const styles = richCard({ shape: "responsive" });

  return (
    <li className={styles.container}>
      <div className={styles.root}>
        <div className={styles.titleContainer}>
          <Box flex="1" minW="0" className={styles.title}>
            <Text w={titleWidth} />
          </Box>
        </div>
        <div className={styles.contentContainer}>
          <div className={styles.textArea}>
            <Lines count={lines} last={lines === 1 ? "2/3" : "1/2"} />
          </div>
        </div>
        <div className={styles.footerContainer}>
          <Box flex="1" minW="56" display="flex" alignItems="center">
            <HStack gap="2" minW="0">
              <BylineBones />
              <Bone h="4" w="8" />
            </HStack>
          </Box>
          <Box display="flex" alignSelf="end" flexShrink="0" ml="auto">
            <HStack>
              {!hideCategoryBadge && <Bone shape="pill" h="6" w="24" />}
              <Bone h="6" w="12" />
              <Bone h="6" w="6" />
              <Bone h="6" w="6" />
            </HStack>
          </Box>
        </div>
      </div>
    </li>
  );
}

const CARD_SHAPES: { titleWidth: Width; lines: number }[] = [
  { titleWidth: "3/5", lines: 2 },
  { titleWidth: "2/5", lines: 1 },
  { titleWidth: "1/2", lines: 3 },
  { titleWidth: "2/3", lines: 2 },
  { titleWidth: "1/3", lines: 1 },
];

function ThreadListBones({
  hideCategoryBadge = false,
}: {
  hideCategoryBadge?: boolean;
}) {
  return (
    <VStack w="full">
      <WStack justifyContent="flex-end" w="full">
        <Bone h="6" w="28" />
      </WStack>
      <ol className={lstack()}>
        {CARD_SHAPES.map((shape, i) => (
          <ThreadCardBones
            key={i}
            {...shape}
            hideCategoryBadge={hideCategoryBadge}
          />
        ))}
      </ol>
    </VStack>
  );
}

export function ThreadListSkeleton({
  hideCategoryBadge,
}: {
  hideCategoryBadge?: boolean;
}) {
  return (
    <SkeletonHandoff>
      <ThreadListBones hideCategoryBadge={hideCategoryBadge} />
    </SkeletonHandoff>
  );
}

export function ThreadIndexSkeleton() {
  return (
    <SkeletonHandoff>
      <LStack>
        <HStack w="full" gap="0">
          <Bone h="10" w="full" borderRightRadius="none" />
          <Bone h="10" w="20" borderLeftRadius="none" />
        </HStack>
        <styled.ol display="flex" flexDirection="column" gap="3" w="full">
          {CARD_SHAPES.map((shape, i) => (
            <ThreadCardBones key={i} {...shape} hideCategoryBadge={false} />
          ))}
        </styled.ol>
      </LStack>
    </SkeletonHandoff>
  );
}

function QuickShareBones() {
  return (
    <CardBox bgColor="bg.default" p="2" w="full">
      <LStack gap="2">
        <Bone h="10" w="full" borderRadius="md" />
        <Box px="1" w="full">
          <Text w="2/5" />
        </Box>
        <WStack w="full">
          <HStack gap="2">
            <Bone h="8" w="32" borderRadius="md" />
            <Bone h="8" w="24" borderRadius="md" />
          </HStack>
          <Bone h="8" w="20" borderRadius="md" />
        </WStack>
      </LStack>
    </CardBox>
  );
}

function ThreadFeedBones({
  showQuickShare,
  hideCategoryBadge,
}: {
  showQuickShare: boolean;
  hideCategoryBadge?: boolean;
}) {
  return (
    <LStack>
      {showQuickShare && <QuickShareBones />}
      <ThreadListBones hideCategoryBadge={hideCategoryBadge} />
    </LStack>
  );
}

function CategoryCardBones({ category }: { category?: CategoryTree }) {
  const cover = getAssetURL(category?.cover_image?.path);
  const children = category?.children ?? [];

  return (
    <CardBox
      position="relative"
      style={category ? categoryColourCSS(category.colour) : undefined}
      borderColor={category ? "colorPalette.border" : "border.subtle"}
      borderLeftWidth="thick"
      borderLeftStyle="solid"
      display="flex"
      justifyContent="space-between"
      gap="0"
      p="0"
      overflow="hidden"
    >
      {cover && (
        <styled.img
          src={cover}
          alt=""
          aria-hidden="true"
          w="full"
          aspectRatio="[4/1]"
          objectFit="cover"
          flexShrink="0"
        />
      )}
      <LStack p="1">
        <LStack h="full" gap="1" justifyContent="space-between">
          <LStack h="full" gap="1">
            <Heading>
              {category ? <Words>{category.name}</Words> : <Text w="1/2" />}
            </Heading>
            {category ? (
              category.description && (
                <styled.p fontSize="sm">
                  <Words>{category.description}</Words>
                </styled.p>
              )
            ) : (
              <styled.div fontSize="sm" w="full">
                <Lines count={1} last="3/4" />
              </styled.div>
            )}
          </LStack>
          <HStack fontSize="sm">
            <Text w="20" />
          </HStack>
        </LStack>
        {children.length > 0 && (
          <CardRows>
            {children.map((c) => (
              <CardBox
                key={c.id}
                style={categoryColourCSS(c.colour)}
                borderColor="bg.subtle"
                borderWidth="hairline"
                borderStyle="solid"
                borderLeftColor="colorPalette.border"
                borderLeftWidth="thick"
                borderLeftStyle="solid"
                boxShadow="[none]"
                px="2"
                py="1"
              >
                <Heading fontSize="sm">
                  <Words>{c.name}</Words>
                </Heading>
              </CardBox>
            ))}
          </CardRows>
        )}
      </LStack>
    </CardBox>
  );
}

function CategoryCardsBones({
  layout,
  categories,
  fallbackCount,
}: {
  layout: "grid" | "list";
  categories?: CategoryTree[];
  fallbackCount: number;
}) {
  const cards = categories
    ? categories.map((c) => <CategoryCardBones key={c.id} category={c} />)
    : Array.from({ length: fallbackCount }, (_, i) => (
        <CategoryCardBones key={i} />
      ));

  return layout === "grid" ? (
    <CardGrid>{cards}</CardGrid>
  ) : (
    <CardRows>{cards}</CardRows>
  );
}

function useCategoryTree() {
  const { data } = useCategoryList();
  return data ? buildCategoryTree(data.categories) : undefined;
}

function CategoryIndexBones() {
  const session = useSession();
  const feed = useFeedConfig();
  const tree = useCategoryTree();

  if (feed.source.type !== "categories") return null;

  const mode = feed.source.threadListMode;
  const canPost =
    mode === "uncategorised"
      ? hasPermission(session, Permission.POST_IN_ANY_CATEGORY)
      : hasPermission(session, Permission.CREATE_POST);
  const showQuickShare =
    feed.source.quickShare === "enabled" && canPost && Boolean(session);

  return (
    <LStack gap="8">
      <LStack>
        <WStack alignItems="center">
          <Bone h={{ base: "16", md: "12" }} w="48" borderRadius="md" />
        </WStack>

        <HStack flexWrap="wrap">
          {(tree ?? Array.from({ length: 4 }, () => undefined)).map((c, i) =>
            c ? (
              <Bone key={c.id} shape="pill" h="6">
                <styled.span
                  visibility="hidden"
                  px="2"
                  fontSize="sm"
                  whiteSpace="nowrap"
                >
                  {c.name}
                </styled.span>
              </Bone>
            ) : (
              <Bone key={i} shape="pill" h="6" w="24" />
            ),
          )}
        </HStack>

        <CategoryCardsBones
          layout={feed.layout.type}
          categories={tree}
          fallbackCount={4}
        />
      </LStack>

      {mode !== "none" && (
        <LStack>
          {!showQuickShare && (
            <WStack>
              <Heading>
                <Text w="40" />
              </Heading>
              <Bone h="8" w="24" borderRadius="md" />
            </WStack>
          )}
          <ThreadFeedBones showQuickShare={showQuickShare} />
        </LStack>
      )}
    </LStack>
  );
}

export function FeedSkeleton() {
  const session = useSession();
  const feed = useFeedConfig();

  return (
    <SkeletonHandoff>
      <VStack>
        {feed.source.type === "categories" ? (
          <CategoryIndexBones />
        ) : feed.source.type === "threads" ? (
          <ThreadFeedBones
            showQuickShare={
              feed.source.quickShare === "enabled" && Boolean(session)
            }
          />
        ) : (
          <PageBones />
        )}
      </VStack>
    </SkeletonHandoff>
  );
}

function findCategory(tree: CategoryTree[] | undefined, slug: string) {
  const stack = [...(tree ?? [])];
  while (stack.length) {
    const node = stack.pop()!;
    if (node.slug === slug) return node;
    stack.push(...node.children);
  }
  return undefined;
}

export function CategorySkeleton() {
  const params = useParams<{ category: string }>();
  const slug = decodeURIComponent(params.category ?? "");
  const session = useSession();
  const tree = useCategoryTree();
  const category = findCategory(tree, slug);
  const ancestors = useCategoryAncestors(category);

  const children = category?.children ?? [];
  const cover = getAssetURL(category?.cover_image?.path);
  const showQuickShare =
    Boolean(session) &&
    (hasPermission(session, Permission.POST_IN_ANY_CATEGORY) ||
      isMemberPostableCategory(ancestors.length, children.length > 0));

  return (
    <SkeletonHandoff>
      <LStack>
        {category ? (
          <CategoryBreadcrumbs category={category} />
        ) : (
          <BreadcrumbBones widths={["20", "32"]} />
        )}

        {cover && (
          <Box height="auto" width="full">
            <styled.img
              src={cover}
              alt=""
              aria-hidden="true"
              width="full"
              height="full"
              borderRadius="md"
              objectFit="cover"
              objectPosition="center"
            />
          </Box>
        )}

        <LStack gap="1">
          <WStack alignItems="center">
            <Heading size="2xl" fontWeight="bold">
              {category ? <Words>{category.name}</Words> : <Text w="48" />}
            </Heading>
            <Bone h="8" w="8" borderRadius="md" />
          </WStack>

          {category ? (
            <styled.p>
              {category.description ? (
                <Words>{category.description}</Words>
              ) : (
                <>&nbsp;</>
              )}
            </styled.p>
          ) : (
            <Lines count={1} last="2/3" />
          )}
        </LStack>

        {children.length > 0 && (
          <LStack gap="1">
            <Heading size="sm">
              <Text w="28" />
            </Heading>
            <CategoryCardsBones
              layout="grid"
              categories={children}
              fallbackCount={0}
            />
          </LStack>
        )}

        <ThreadFeedBones showQuickShare={showQuickShare} hideCategoryBadge />
      </LStack>
    </SkeletonHandoff>
  );
}

const REPLY_LINES = [3, 2, 4];

export function ThreadSkeleton() {
  const session = useSession();

  return (
    <SkeletonHandoff>
      <LStack gap="6" pb="12">
        <HStack w="full" gap="3">
          <BreadcrumbBones widths={["20", "28", "40"]} />
          <Bone h="6" w="6" />
        </HStack>

        <styled.article className={cardBox()} p="4" gap="4">
          <LStack gap="4">
            <LStack gap="3">
              <HStack gap="2">
                <BylineBones handle="24" />
                <Bone shape="pill" h="6" w="24" />
              </HStack>
              <Heading
                fontSize="heading.variable.1"
                fontWeight="bold"
                lineHeight="tight"
                w="full"
              >
                <Text w="3/4" />
              </Heading>
            </LStack>
            <Lines count={6} />
          </LStack>

          <WStack
            alignItems="center"
            w="full"
            pt="3"
            borderTopWidth="thin"
            borderTopColor="border.subtle"
          >
            <HStack gap="4">
              <Bone h="6" w="20" />
              <Bone h="6" w="24" />
            </HStack>
            <Bone h="6" w="28" />
          </WStack>
        </styled.article>

        {session && (
          <CardBox w="full" p="2">
            <LStack gap="2">
              <styled.div fontSize="sm">
                <Text w="40" />
              </styled.div>
              <Lines count={2} last="1/3" />
              <WStack w="full">
                <Bone h="8" w="24" borderRadius="md" />
                <Bone h="8" w="20" borderRadius="md" />
              </WStack>
            </LStack>
          </CardBox>
        )}

        <styled.ol display="flex" flexDirection="column" gap="4" w="full">
          {REPLY_LINES.map((count, i) => (
            <styled.li key={i} listStyleType="none">
              <CardBox w="full">
                <LStack gap="2">
                  <WStack>
                    <BylineBones />
                    <HStack>
                      <Bone h="6" w="12" />
                      <Bone h="6" w="6" />
                    </HStack>
                  </WStack>
                  <Lines count={count} last="1/3" />
                </LStack>
              </CardBox>
            </styled.li>
          ))}
        </styled.ol>
      </LStack>
    </SkeletonHandoff>
  );
}

function PageBones() {
  return (
    <LStack gap="6" w="full">
      <Bone h="40" w="full" borderRadius="lg" />
      <LStack gap="3" w="full">
        <Heading size="2xl">
          <Text w="1/2" />
        </Heading>
        <BylineBones />
      </LStack>
      <Lines count={6} />
      <Lines count={4} last="2/5" />
    </LStack>
  );
}

export function PageSkeleton() {
  return (
    <SkeletonHandoff>
      <PageBones />
    </SkeletonHandoff>
  );
}

export function MemberListSkeleton() {
  return (
    <SkeletonHandoff>
      <LStack gap="4" w="full">
        <Bone h="9" w="full" />
        <LStack gap="2" w="full">
          {(["32", "24", "40", "28", "36", "20"] as const).map((w, i) => (
            <HStack key={i} w="full" gap="3" py="1.5">
              <Bone shape="circle" h="9" w="9" />
              <LStack gap="0">
                <Text w={w} />
                <styled.div fontSize="xs">
                  <Text w="16" />
                </styled.div>
              </LStack>
            </HStack>
          ))}
        </LStack>
      </LStack>
    </SkeletonHandoff>
  );
}

export function ContentSkeleton({ label }: { label?: string }) {
  return (
    <SkeletonHandoff label={label}>
      <LStack gap="5" w="full" py="2">
        <Heading>
          <Text w="2/5" />
        </Heading>
        <Lines count={4} />
        <Lines count={3} last="1/4" />
      </LStack>
    </SkeletonHandoff>
  );
}
