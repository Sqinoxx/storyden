import { Category } from "@/api/openapi-schema";

type Node = Pick<Category, "id" | "parent" | "hidden">;

export function hiddenCategoryIDs(categories: Node[]): Set<string> {
  const byID = new Map(categories.map((c) => [c.id, c]));

  const isHidden = (category: Node) => {
    const visited = new Set<string>();
    let current: Node | undefined = category;

    while (current && !visited.has(current.id)) {
      if (current.hidden) return true;
      visited.add(current.id);
      current = current.parent ? byID.get(current.parent) : undefined;
    }

    return false;
  };

  return new Set(categories.filter(isHidden).map((c) => c.id));
}
