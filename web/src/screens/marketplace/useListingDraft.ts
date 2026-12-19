import { useCallback, useEffect, useRef, useState } from "react";
import { UseFormReturn } from "react-hook-form";

import { Asset, Listing } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import {
  clearListingDraft,
  listingDraftKey,
  readListingDraft,
  writeListingDraft,
} from "@/lib/marketplace/listingDraft";

import { Form } from "./useListingForm";

type Options = {
  form: UseFormReturn<Form>;
  listing?: Listing;
  assets: Asset[];
  setAssets: (assets: Asset[]) => void;
  publishing: boolean;
};

export function useListingDraft({
  form,
  listing,
  assets,
  setAssets,
  publishing,
}: Options) {
  const session = useSession();
  const key = session ? listingDraftKey(session.id, listing?.slug) : undefined;
  const [restoredAt, setRestoredAt] = useState<string>();
  const [hasDraft, setHasDraft] = useState(false);

  const keyRef = useRef(key);
  const restoredFor = useRef<string | undefined>(undefined);
  const touched = useRef(false);
  const assetsRef = useRef(assets);
  const publishingRef = useRef(publishing);

  useEffect(() => {
    keyRef.current = key;
    publishingRef.current = publishing;
  }, [key, publishing]);

  const save = useCallback(() => {
    const k = keyRef.current;
    if (!k || publishingRef.current) return;
    writeListingDraft(k, form.getValues(), assetsRef.current);
    setHasDraft(true);
  }, [form]);

  useEffect(() => {
    if (!key || restoredFor.current === key) return;
    restoredFor.current = key;

    if (touched.current) {
      save();
      return;
    }

    const draft = readListingDraft(key);
    if (!draft) return;

    if (listing && new Date(draft.savedAt) <= new Date(listing.updatedAt)) {
      clearListingDraft(key);
      return;
    }

    form.reset({ ...form.getValues(), ...draft.values } as Form, {
      keepDefaultValues: true,
    });
    assetsRef.current = draft.assets;
    setAssets(draft.assets);
    setRestoredAt(draft.savedAt);
    setHasDraft(true);
  }, [key, listing, form, setAssets, save]);

  useEffect(() => {
    const sub = form.watch((_, info) => {
      if (info.type !== "change") return;
      touched.current = true;
      save();
    });
    return () => sub.unsubscribe();
  }, [form, save]);

  useEffect(() => {
    if (assets === assetsRef.current) return;
    assetsRef.current = assets;
    touched.current = true;
    save();
  }, [assets, save]);

  useEffect(
    () => () => {
      if (publishingRef.current && keyRef.current) {
        clearListingDraft(keyRef.current);
      }
    },
    [],
  );

  const discard = useCallback(() => {
    if (keyRef.current) clearListingDraft(keyRef.current);
    const category = form.getValues("category");
    const defaults = form.formState.defaultValues;
    form.reset({
      ...defaults,
      category: defaults?.category || category,
    } as Form);
    const initial = listing?.assets ?? [];
    assetsRef.current = initial;
    setAssets(initial);
    touched.current = false;
    setRestoredAt(undefined);
    setHasDraft(false);
  }, [form, listing, setAssets]);

  return { restoredAt, hasDraft, discard };
}
