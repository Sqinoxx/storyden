"use client";

import { useMemo } from "react";

import { useCategoryList } from "@/api/openapi-client/categories";

import { hiddenCategoryIDs } from "./hidden";

export function useHiddenCategoryIDs(): Set<string> {
  const { data } = useCategoryList();

  return useMemo(() => hiddenCategoryIDs(data?.categories ?? []), [data]);
}
