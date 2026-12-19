"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { handle } from "@/api/client";
import { authEmailVerify } from "@/api/openapi-client/auth";
import { Account } from "@/api/openapi-schema";
import { resendVerificationEmail } from "@/api/verification";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormErrorText } from "@/components/ui/form/FormErrorText";
import { PinInputField } from "@/components/ui/form/PinInputField";
import { Heading } from "@/components/ui/heading";
import { Input } from "@/components/ui/input";
import { useTranslation } from "@/lib/i18n";
import { vstack } from "@/styled-system/patterns";

export const FormSchema = z.object({
  email: z.string().email("Please enter a valid email address"),
  code: z.string().length(6, "Please enter the 6 digit code from your email."),
});
export type Form = z.infer<typeof FormSchema>;

type Props = {
  initialAccount?: Account;
  returnURL?: string;
};

export function EmailVerificationScreen(props: Props) {
  const t = useTranslation();
  const probablyEmail = props.initialAccount?.email_addresses.find(
    (e) => e.verified === false,
  );

  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: {
      email: probablyEmail?.email_address,
    },
  });

  const [isResending, setResending] = useState(false);

  async function handleResend() {
    setResending(true);

    try {
      // The address in the field wins so a mistyped signup can still be fixed.
      await toast
        .promise(resendVerificationEmail(form.getValues("email")), {
          loading: t.verification.sendingCode,
          success: t.verification.codeSent,
          error: t.verification.resendError,
        })
        .unwrap();
    } catch {
      // Already reported by the toast.
    } finally {
      setResending(false);
    }
  }

  const handleSubmit = form.handleSubmit(async (data) => {
    await handle(
      async () => {
        await authEmailVerify({
          email: data.email,
          code: data.code,
        });

        // Hard redirect: forces a full page reload so the server renders the
        // now-verified state immediately, instead of a stale cached session.
        window.location.href = props.returnURL ?? "/";
      },
      {
        errorToast: false,
        async onError(e) {
          form.setError("root", {
            message: "Invalid email or code.",
          });
        },
      },
    );
  });

  return (
    <form className={vstack()} onSubmit={handleSubmit}>
      <Heading>{t.verification.screenTitle}</Heading>
      <p>{t.verification.checkEmailForCode}</p>

      <FormControl>
        <Input
          type="email"
          placeholder={t.settings.email.placeholder}
          {...form.register("email")}
        />
        <FormErrorText>{form.formState.errors["email"]?.message}</FormErrorText>
      </FormControl>

      <FormControl>
        <PinInputField control={form.control} name="code" length={6} />
        <FormErrorText>{form.formState.errors["code"]?.message}</FormErrorText>
      </FormControl>

      <Button
        w="full"
        loading={form.formState.isSubmitting}
        disabled={!form.formState.isValid}
      >
        {t.verification.verify}
      </Button>

      <FormErrorText>{form.formState.errors["root"]?.message}</FormErrorText>

      <Button
        type="button"
        w="full"
        variant="subtle"
        onClick={handleResend}
        loading={isResending}
      >
        {t.verification.sendNewCode}
      </Button>

      {props.returnURL && (
        <Link className="link" href={props.returnURL}>
          {t.verification.backToPreviousPage}
        </Link>
      )}
    </form>
  );
}
