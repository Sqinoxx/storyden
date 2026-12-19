import { Bone, SkeletonHandoff } from "@/components/ui/skeleton";
import { css } from "@/styled-system/css";
import { CardBox, HStack, LStack, VStack, WStack } from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";
import { richCard } from "@/styled-system/recipes";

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
  "20": css({ w: "20" }),
  "24": css({ w: "24" }),
  "28": css({ w: "28" }),
  "32": css({ w: "32" }),
  "36": css({ w: "36" }),
  "40": css({ w: "40" }),
};

type Width = keyof typeof width;

const LINE_WIDTHS: Width[] = ["full", "11/12", "full", "4/5", "full", "2/3"];

function Lines({ count, last = "3/5" }: { count: number; last?: Width }) {
  return (
    <LStack gap="2.5" w="full">
      {Array.from({ length: count }, (_, i) => (
        <Bone
          key={i}
          className={
            width[i === count - 1 ? last : LINE_WIDTHS[i % LINE_WIDTHS.length]!]
          }
        />
      ))}
    </LStack>
  );
}

function ThreadCardBones({
  titleWidth,
  lines,
}: {
  titleWidth: Width;
  lines: number;
}) {
  const styles = richCard({ shape: "responsive" });

  return (
    <li className={styles.container}>
      <div className={styles.root}>
        <div className={styles.titleContainer}>
          <Bone h="5" my="1" className={width[titleWidth]} />
        </div>
        <div className={styles.contentContainer}>
          <LStack gap="2" w="full" py="1">
            {Array.from({ length: lines }, (_, i) => (
              <Bone key={i} w={i === lines - 1 ? "1/2" : "full"} />
            ))}
          </LStack>
        </div>
        <div className={styles.footerContainer}>
          <HStack w="full" justify="space-between">
            <Bone shape="pill" h="5" w="20" />
            <HStack gap="2">
              <Bone shape="pill" h="6" w="12" />
              <Bone shape="circle" h="6" w="6" />
              <Bone shape="circle" h="6" w="6" />
            </HStack>
          </HStack>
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

export function ThreadListSkeleton() {
  return (
    <SkeletonHandoff>
      <VStack w="full">
        <WStack justifyContent="flex-end" w="full">
          <Bone h="6" w="24" />
        </WStack>
        <ol className={lstack()}>
          {CARD_SHAPES.map((shape, i) => (
            <ThreadCardBones key={i} {...shape} />
          ))}
        </ol>
      </VStack>
    </SkeletonHandoff>
  );
}

function Byline() {
  return (
    <HStack gap="2">
      <Bone shape="circle" h="6" w="6" />
      <Bone w="24" />
      <Bone w="16" />
    </HStack>
  );
}

export function ThreadSkeleton() {
  return (
    <SkeletonHandoff>
      <LStack gap="6" pb="12">
        <HStack w="full" justify="space-between">
          <HStack gap="2">
            <Bone w="16" />
            <Bone w="24" />
          </HStack>
          <Bone shape="circle" h="6" w="6" />
        </HStack>

        <CardBox w="full" p="4">
          <LStack gap="4">
            <Byline />
            <Bone h="7" w="3/4" />
            <Lines count={6} />
          </LStack>
        </CardBox>

        {[3, 2].map((count, i) => (
          <CardBox key={i} w="full" p="4">
            <LStack gap="3">
              <Byline />
              <Lines count={count} last="1/3" />
            </LStack>
          </CardBox>
        ))}
      </LStack>
    </SkeletonHandoff>
  );
}

export function PageSkeleton() {
  return (
    <SkeletonHandoff>
      <LStack gap="6" w="full">
        <Bone h="40" w="full" borderRadius="lg" />
        <LStack gap="3" w="full">
          <Bone h="9" w="1/2" />
          <Byline />
        </LStack>
        <Lines count={6} />
        <Lines count={4} last="2/5" />
      </LStack>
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
              <LStack gap="1.5">
                <Bone className={width[w]} />
                <Bone h="2.5" w="16" />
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
        <Bone h="6" w="2/5" />
        <Lines count={4} />
        <Lines count={3} last="1/4" />
      </LStack>
    </SkeletonHandoff>
  );
}
