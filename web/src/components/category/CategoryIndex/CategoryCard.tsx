"use client";

import Link from "next/link";

import { Heading } from "@/components/ui/heading";
import { BulletIcon } from "@/components/ui/icons/Bullet";
import { CategoryIcon } from "@/components/ui/icons/Category";
import { DiscussionIcon } from "@/components/ui/icons/Discussion";
import { HideIcon } from "@/components/ui/icons/HideIcon";
import { CardRows } from "@/components/ui/rich-card";
import { categoryColourCSS } from "@/lib/category/colours";
import { useHiddenCategoryIDs } from "@/lib/category/useHiddenCategories";
import { CategoryTree } from "@/lib/category/tree";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { linkOverlay } from "@/styled-system/patterns";
import { getAssetURL } from "@/utils/asset";
import { useTranslation } from "@/lib/i18n";

import { CategoryMenu } from "../CategoryMenu/CategoryMenu";

type CategoryCardProps = {
  category: CategoryTree;
  showChildren: boolean;
};

export function CategoryCard({ category, showChildren }: CategoryCardProps) {
  const cssProps = categoryColourCSS(category.colour);
  const t = useTranslation();
  const hiddenIDs = useHiddenCategoryIDs();
  const isHidden = hiddenIDs.has(category.id);

  const hasSubcategories = category.children.length > 0;

  const plural =
    category.children.length === 1 ? t.category.subcategory : t.category.subcategories;

  const coverImageURL = getAssetURL(category.cover_image?.path);

  return (
    <CardBox
      position="relative"
      style={cssProps}
      borderColor="colorPalette.border"
      borderLeftWidth="thick"
      borderLeftStyle="solid"
      display="flex"
      justifyContent="space-between"
      gap="0"
      p="0"
      overflow="hidden"
      opacity={isHidden ? "5" : undefined}
      data-hidden-category={isHidden ? "" : undefined}
    >
      {coverImageURL && (
        <styled.img loading="lazy" decoding="async"
          src={coverImageURL}
          alt="" // No alt image, decorative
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
            <WStack alignItems="start">
              <Link className={linkOverlay()} href={`/d/${category.slug}`}>
                <Heading display="flex" alignItems="center" gap="1">
                  {category.name}
                  {isHidden && (
                    <HideIcon w="4" h="4" aria-label={t.category.hidden} />
                  )}
                </Heading>
              </Link>

              <CategoryMenu category={category} />
            </WStack>

            <styled.p color="fg.muted" fontSize="sm">
              {category.description}
            </styled.p>
          </LStack>

          <WStack>
            <HStack gap="1" color="fg.subtle" fontSize="sm">
              <DiscussionIcon w="4" />
              <styled.p>{category.postCount} {category.postCount === 1 ? t.category.thread : t.category.threads}</styled.p>
              {hasSubcategories && (
                <HStack gap="1" color="fg.subtle" fontSize="sm">
                  <CategoryIcon w="4" />
                  <styled.p>
                    {category.children.length} {plural}
                  </styled.p>
                </HStack>
              )}
            </HStack>
          </WStack>
        </LStack>

        {hasSubcategories && showChildren && (
          <CardRows>
            {category.children.map((c) => {
              const cssProps = categoryColourCSS(c.colour);

              return (
                <CardBox
                  key={c.id}
                  position="relative"
                  style={cssProps}
                  borderColor="bg.subtle"
                  borderWidth="hairline"
                  borderStyle="solid"
                  borderLeftColor="colorPalette.border"
                  borderLeftWidth="thick"
                  borderLeftStyle="solid"
                  display="flex"
                  justifyContent="space-between"
                  gap="4"
                  boxShadow="[none]"
                  opacity={!isHidden && hiddenIDs.has(c.id) ? "5" : undefined}
                  px="2"
                  py="1"
                >
                  <WStack alignItems="start">
                    <HStack gap="1">
                      <Link className={linkOverlay()} href={`/d/${c.slug}`}>
                        <Heading
                          display="flex"
                          alignItems="center"
                          gap="1"
                          textWrap="nowrap"
                          fontSize="sm"
                        >
                          {c.name}
                          {!isHidden && hiddenIDs.has(c.id) && (
                            <HideIcon
                              w="3"
                              h="3"
                              aria-label={t.category.hidden}
                            />
                          )}
                        </Heading>
                      </Link>
                      <BulletIcon />
                      <styled.p lineClamp={1} color="fg.muted" fontSize="sm">
                        {c.description}
                      </styled.p>
                    </HStack>
                    <CategoryMenu category={c} />
                  </WStack>
                </CardBox>
              );
            })}
          </CardRows>
        )}
      </LStack>
    </CardBox>
  );
}
