import { recheckSession } from "./client";
import { RequestError, buildRequest, buildResult } from "./common";
import { DatagraphSearchParams, DatagraphSearchResult } from "./openapi-schema";

export async function streamDatagraphSearch(
  params: DatagraphSearchParams,
  onResults: (result: DatagraphSearchResult) => void,
): Promise<DatagraphSearchResult> {
  const response = await fetch(
    buildRequest({ url: "/datagraph/stream", params, cache: "no-store" }),
  );

  if (response.status === 401) {
    recheckSession();
  }

  if (!response.ok || !response.body) {
    return buildResult<DatagraphSearchResult>(response);
  }

  const reader = response.body
    .pipeThrough(new TextDecoderStream() as TransformStream<Uint8Array, string>)
    .getReader();

  let buffer = "";
  let latest: DatagraphSearchResult | undefined;

  while (true) {
    const { done, value } = await reader.read();
    if (done) break;

    const blocks = (buffer + value).split("\n\n");
    buffer = blocks.pop() ?? "";

    for (const block of blocks) {
      const { event, data } = parseEvent(block);

      if (event === "results") {
        latest = JSON.parse(data) as DatagraphSearchResult;
        onResults(latest);
      } else if (event === "done" && latest) {
        return latest;
      } else if (event === "error") {
        throw interrupted();
      }
    }
  }

  throw interrupted();
}

function parseEvent(block: string) {
  let event = "";
  let data = "";

  for (const line of block.split("\n")) {
    if (line.startsWith("event: ")) event = line.slice(7);
    if (line.startsWith("data: ")) data += line.slice(6);
  }

  return { event, data };
}

function interrupted() {
  return new RequestError(
    "Die Suche wurde unterbrochen. Bitte versuche es noch einmal.",
    502,
  );
}
