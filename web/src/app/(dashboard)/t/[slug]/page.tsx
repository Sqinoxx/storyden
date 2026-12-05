import { z } from "zod";

import { getServerSession } from "@/auth/server-session";
import { getSettings } from "@/lib/settings/settings-server";
import { threadGetCached } from "@/lib/thread/server-thread-get";
import { ThreadScreen } from "@/screens/thread/ThreadScreen/ThreadScreen";

export type Props = {
  params: Promise<{
    slug: string;
  }>;
  searchParams: Promise<Query>;
};

const QuerySchema = z.object({
  page: z
    .string()
    .transform((v) => parseInt(v, 10))
    .optional(),
  sort: z.enum(["asc", "desc"]).optional(),
});

type Query = z.infer<typeof QuerySchema>;

export default async function Page(props: Props) {
  const { slug } = await props.params;
  const searchParams = await props.searchParams;

  const { page, sort } = QuerySchema.parse(searchParams);

  const [{ data }, session, settings] = await Promise.all([
    threadGetCached(slug, page?.toString(), sort),
    getServerSession(),
    getSettings(),
  ]);

  return (
    <ThreadScreen
      initialSession={session}
      initialPage={page}
      slug={slug}
      thread={data}
      initialSettings={settings}
      initialSignatureConfig={settings.metadata.signatures}
    />
  );
}

export async function generateMetadata(props: Props) {
  const params = await props.params;
  try {
    const [settings, { data }] = await Promise.all([
      getSettings(),
      threadGetCached(params.slug),
    ]);

    return {
      title: `${data.title} | ${settings.title}`,
      description: data.description,
    };
  } catch (e) {
    return {
      title: "Thread Not Found",
      description: "The thread you are looking for does not exist.",
    };
  }
}
