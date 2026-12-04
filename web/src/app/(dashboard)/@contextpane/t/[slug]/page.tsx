import { threadGetCached } from "@/lib/thread/server-thread-get";
import { ThreadScreenContextPane } from "@/screens/thread/ThreadScreen/ThreadScreenContextPane";

export default async function Page(props: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await props.params;

  try {
    const { data } = await threadGetCached(slug);

    return <ThreadScreenContextPane slug={slug} thread={data} />;
  } catch (e) {
    console.error(e);
    return null;
  }
}
