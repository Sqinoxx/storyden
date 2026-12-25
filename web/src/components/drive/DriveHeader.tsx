"use client";

import { useRouter } from "next/navigation";
import { ReactNode, useTransition } from "react";

import { DriveCrumb, DriveFolder } from "@/api/openapi-schema";
import {
  BreadcrumbLink,
  BreadcrumbTrail,
} from "@/components/ui/breadcrumb-trail";
import { Heading } from "@/components/ui/heading";
import { ArrowLeftIcon } from "@/components/ui/icons/Arrow";
import { IconButton } from "@/components/ui/icon-button";
import { useTranslation } from "@/lib/i18n";
import { HStack, LStack, styled } from "@/styled-system/jsx";

import { getDriveFolderHref } from "./url";

type Props = {
  folder: DriveFolder;
  breadcrumbs?: DriveCrumb[];
  summary?: ReactNode;
};

export function DriveHeader({ folder, breadcrumbs = [], summary }: Props) {
  const t = useTranslation();
  const router = useRouter();
  const [leaving, startTransition] = useTransition();

  const [, ...nested] = breadcrumbs;
  const trail = [
    { name: t.nav.drive, href: "/drive" },
    { name: folder.name, href: getDriveFolderHref(folder.id) },
    ...nested.map((crumb) => ({
      name: crumb.name,
      href: getDriveFolderHref(folder.id, crumb.id),
    })),
  ];
  const current = trail[trail.length - 1]!;
  const ancestors = trail.slice(0, -1);
  const parent = ancestors[ancestors.length - 1]!;

  return (
    <LStack gap="2">
      <HStack w="full" gap="1" minW="0">
        <IconButton
          type="button"
          size="sm"
          variant="ghost"
          ml="-2"
          flexShrink="0"
          loading={leaving}
          aria-label={t.drive.levelUp}
          title={t.drive.levelUp}
          onClick={() => startTransition(() => router.push(parent.href))}
        >
          <ArrowLeftIcon width="4" height="4" />
        </IconButton>
        <BreadcrumbTrail>
          {ancestors.map((crumb) => (
            <BreadcrumbLink key={crumb.href} href={crumb.href}>
              {crumb.name}
            </BreadcrumbLink>
          ))}
        </BreadcrumbTrail>
      </HStack>

      <LStack gap="1">
        <Heading as="h1" size="lg" overflowWrap="anywhere">
          {current.name}
        </Heading>
        {nested.length === 0 && folder.description && (
          <styled.p color="fg.muted" maxW="prose">
            {folder.description}
          </styled.p>
        )}
        {summary && (
          <styled.div color="fg.muted" fontSize="sm">
            {summary}
          </styled.div>
        )}
      </LStack>
    </LStack>
  );
}
