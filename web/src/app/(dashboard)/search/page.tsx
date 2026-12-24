import { z } from "zod";

import { UnreadyBanner } from "@/components/site/Unready";
import { DatagraphKindSchema } from "@/lib/datagraph/schema";
import { SearchScreen } from "@/screens/search/SearchScreen";

type Props = {
  searchParams: Promise<Query>;
};

const QuerySchema = z.object({
  q: z.string().optional(),
  page: z
    .string()
    .transform((v) => parseInt(v, 10))
    .optional(),
  kind: z
    .preprocess((arg: unknown) => {
      if (typeof arg === "string") {
        return [arg];
      }

      return arg;
    }, z.array(DatagraphKindSchema))
    .optional(),
  authors: z
    .preprocess((arg: unknown) => {
      if (typeof arg === "string") {
        return [arg];
      }

      return arg;
    }, z.array(z.string()))
    .optional(),
  categories: z
    .preprocess((arg: unknown) => {
      if (typeof arg === "string") {
        return [arg];
      }

      return arg;
    }, z.array(z.string()))
    .optional(),
  tags: z
    .preprocess((arg: unknown) => {
      if (typeof arg === "string") {
        return [arg];
      }

      return arg;
    }, z.array(z.string()))
    .optional(),
});

type Query = z.infer<typeof QuerySchema>;

export default async function Page(props: Props) {
  try {
    const searchParams = await props.searchParams;

    const params = QuerySchema.parse(searchParams);

    return (
      <SearchScreen
        initialQuery={params.q ?? ""}
        initialPage={params.page ?? 1}
        initialKind={params.kind ?? []}
        initialAuthors={params.authors ?? []}
        initialCategories={params.categories ?? []}
        initialTags={params.tags ?? []}
      />
    );
  } catch (e) {
    return <UnreadyBanner error={e} />;
  }
}
