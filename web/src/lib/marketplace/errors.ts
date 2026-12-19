import { useCallback } from "react";

import { RequestError, parseProblemDetails } from "@/api/common";
import { useTranslation } from "@/lib/i18n";

export type ErrorDescription = {
  title: string;
  description?: string;
};

export type ListingAction = "create" | "save" | "offer" | "upload" | "other";

const GENERIC_TITLES = new Set([
  "Error",
  "Bad Request",
  "Unauthorized",
  "Forbidden",
  "Not Found",
  "Conflict",
  "Gone",
  "Payload Too Large",
  "Request Entity Too Large",
  "Unprocessable Entity",
  "Too Many Requests",
  "Internal Server Error",
  "Bad Gateway",
  "Service Unavailable",
  "Gateway Timeout",
  "An unexpected error occurred.",
  "An unexpected error occurred",
]);

function specificTitle(title: string | undefined): string | undefined {
  if (!title || GENERIC_TITLES.has(title.trim())) return undefined;
  return title;
}

function errorStatus(error: unknown): number | undefined {
  return error instanceof RequestError ? error.status : undefined;
}

function errorTitle(error: unknown): string | undefined {
  if (error instanceof RequestError) return error.problem?.title;
  return parseProblemDetails(error)?.title;
}

function isOffline(error: unknown): boolean {
  if (typeof navigator !== "undefined" && navigator.onLine === false) {
    return true;
  }
  return error instanceof TypeError;
}

export function useListingErrorMessage() {
  const t = useTranslation();
  const e = t.marketplace.errors;

  return useCallback(
    (error: unknown, action: ListingAction = "other"): ErrorDescription => {
      const title = {
        create: e.createFailed,
        save: e.saveFailed,
        offer: e.offerFailed,
        upload: e.uploadFailed,
        other: e.actionFailed,
      }[action];

      if (isOffline(error)) {
        return { title, description: e.offline };
      }

      const specific = specificTitle(errorTitle(error));
      if (specific) {
        return { title, description: specific };
      }

      const status = errorStatus(error);
      const description =
        status === undefined
          ? e.unknown
          : status === 400 || status === 422
            ? e.badRequest
            : status === 403
              ? e.forbidden
              : status === 404 || status === 410
                ? e.notFound
                : status === 413
                  ? e.tooLarge
                  : status === 429
                    ? e.rateLimited
                    : status >= 500
                      ? e.server
                      : e.unknown;

      return { title, description };
    },
    [e],
  );
}
