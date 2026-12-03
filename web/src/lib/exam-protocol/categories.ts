import { AccessPass, Category } from "@/api/openapi-schema";
import { CategoryTree, buildCategoryTree } from "@/lib/category/tree";

export type CategoryOption = { id: string; name: string; depth: number };

export function lockedCategoryOptions(
  categories: Category[],
  passes: AccessPass[],
): CategoryOption[] {
  const roots = new Set(passes.flatMap((p) => p.category_ids));
  const out: CategoryOption[] = [];

  const walk = (nodes: CategoryTree[], depth: number, locked: boolean) => {
    nodes.forEach((n) => {
      const isLocked = locked || roots.has(n.id);
      if (isLocked) out.push({ id: n.id, name: n.name, depth });
      walk(n.children, depth + 1, isLocked);
    });
  };
  walk(buildCategoryTree(categories), 0, false);

  return out;
}
