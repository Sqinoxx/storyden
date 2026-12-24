import { useState } from "react";
import useSWR from "swr";

import {
  DatagraphSearchParams,
  DatagraphSearchResult,
} from "@/api/openapi-schema";
import { streamDatagraphSearch } from "@/api/search-stream";

type PartialResults = Record<string, DatagraphSearchResult>;

export function useStreamingSearch(
  params: DatagraphSearchParams,
  enabled: boolean,
) {
  const key = JSON.stringify(params);
  const [partial, setPartial] = useState<PartialResults>({});

  const { data, error } = useSWR(
    enabled ? ["/datagraph/stream", key] : null,
    () =>
      streamDatagraphSearch(params, (results) =>
        setPartial((prev) => ({ ...prev, [key]: results })),
      ),
  );

  const results = enabled ? (data ?? partial[key]) : undefined;
  const isSearching = enabled && !data && !error;

  return {
    results,
    isSearching,
    error: results?.items.length ? undefined : error,
  };
}
