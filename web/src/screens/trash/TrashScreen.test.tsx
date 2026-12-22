import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { Account, Permission } from "@/api/openapi-schema";
import { de } from "@/lib/i18n/translations/de";

import { TrashScreen } from "./TrashScreen";

const { restore, useTrashList } = vi.hoisted(() => ({
  restore: vi.fn(),
  useTrashList: vi.fn(),
}));

vi.mock("nuqs", () => {
  const parser = { withDefault: (value: unknown) => value };
  return {
    parseAsInteger: parser,
    parseAsStringLiteral: () => parser,
    useQueryState: (_key: string, initial: unknown) => useState(initial),
  };
});
vi.mock("@/api/openapi-client/trash", () => ({ useTrashList }));
vi.mock("@/lib/trash/useTrashRestore", () => ({
  useTrashRestore: () => ({ restore }),
}));
vi.mock("@/auth", () => ({ useSession: () => undefined }));
vi.mock("src/auth", () => ({ useSession: () => undefined }));
vi.mock("@/lib/i18n", () => ({
  useTranslation: () => de,
  useLanguage: () => ({ language: "de", t: de }),
}));
vi.mock("@/components/site/Unready", () => ({ Unready: () => null }));

const account = (id: string, permissions: Permission[] = []) =>
  ({ id, name: id, roles: [{ id: "r", permissions }] }) as unknown as Account;

const item = (overrides = {}) => ({
  id: "item-1",
  kind: "thread",
  slug: "mein-thread",
  title: "Mein Thread",
  description: "Kurztext",
  owner: { id: "me", name: "me" },
  deleted_by: { id: "me", name: "me" },
  deleted_at: new Date().toISOString(),
  expires_at: new Date(Date.now() + 12 * 24 * 3600 * 1000 - 1000).toISOString(),
  ...overrides,
});

const show = (session: Account, items: unknown[]) => {
  useTrashList.mockReturnValue({
    data: { items, current_page: 1, total_pages: 1, page_size: 50, results: 1 },
  });
  render(<TrashScreen session={session} />);
};

describe("TrashScreen", () => {
  beforeEach(() => {
    restore.mockResolvedValue(undefined);
  });

  it("restores an item", async () => {
    show(account("me"), [item()]);

    expect(screen.getByText("Mein Thread")).toBeTruthy();
    expect(screen.getByText("Noch 12 Tage")).toBeTruthy();
    expect(screen.queryByText("Von me")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: /Wiederherstellen/ }));
    await waitFor(() => expect(restore).toHaveBeenCalledWith("item-1"));
  });

  it("shows an empty state", () => {
    show(account("me"), []);
    expect(screen.getByText("Der Papierkorb ist leer.")).toBeTruthy();
  });

  it("only offers everyone's trash to moderators", async () => {
    show(account("me"), []);
    expect(screen.queryByRole("radiogroup")).toBeNull();

    show(account("mod", [Permission.MANAGE_POSTS]), [item()]);
    expect(screen.getByText("Von me")).toBeTruthy();
    expect(screen.getByText("Gelöscht von me")).toBeTruthy();

    fireEvent.click(screen.getByLabelText("Alles"));
    await waitFor(() =>
      expect(useTrashList).toHaveBeenLastCalledWith({
        page: "1",
        scope: "all",
      }),
    );
  });
});
