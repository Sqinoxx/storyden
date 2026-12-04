import { AuthMode, RegistrationMode } from "@/api/openapi-schema";
import { authProviderList } from "@/api/openapi-server/auth";
import * as Alert from "@/components/ui/alert";
import { InfoIcon } from "@/components/ui/icons/Info";
import { Trans } from "@/lib/i18n";
import { VStack, styled } from "@/styled-system/jsx";

import { RegisterEmailForm } from "./RegisterEmail/RegisterEmailForm";
import { RegisterHandleForm } from "./RegisterHandle/RegisterHandleForm";
import { RegisterPhoneForm } from "./RegisterPhone/RegisterPhoneForm";

type Props = {
  invitationID?: string;
  registrationMode: RegistrationMode;
};

export async function RegisterScreen({
  invitationID,
  registrationMode,
}: Props) {
  const { data } = await authProviderList({
    cache: "no-store",
  });

  const isInviteOnly = registrationMode === RegistrationMode.invitation;
  if (isInviteOnly && !invitationID) {
    return (
      <VStack textAlign="center">
        <styled.h1 fontWeight="bold">
          <Trans path="auth.inviteOnlyTitle" />
        </styled.h1>
        <styled.p color="fg.muted" textWrap="balance">
          <Trans path="auth.inviteOnlyDescription" />
        </styled.p>
      </VStack>
    );
  }

  const isDisabled = registrationMode === RegistrationMode.disabled;
  if (isDisabled) {
    return (
      <VStack textAlign="center">
        <styled.h1 fontWeight="bold">
          <Trans path="auth.registrationClosedTitle" />
        </styled.h1>
        <styled.p color="fg.muted" textWrap="balance">
          <Trans path="auth.registrationClosedDescription" />
        </styled.p>
      </VStack>
    );
  }

  const form = getForm(data.mode, invitationID);
  if (!form) {
    console.error("no authentication modes available");

    return (
      <VStack>
        <p>
          <Trans path="auth.instancePrivate" />
        </p>
      </VStack>
    );
  }

  return (
    <VStack w="full" gap="4">
      <Alert.Root>
        <Alert.Icon asChild>
          <InfoIcon />
        </Alert.Icon>
        <Alert.Content>
          <Alert.Title>Kurzer Hinweis</Alert.Title>
          <Alert.Description>
            Nutze für die Anmeldung am besten eine private E-Mail-Adresse statt
            deiner Uni-Adresse. Als Benutzername passt ein Spitzname besser als
            dein echter Name.
          </Alert.Description>
        </Alert.Content>
      </Alert.Root>

      {form}
    </VStack>
  );
}

function getForm(mode: AuthMode | undefined, invitationID: string | undefined) {
  switch (mode) {
    case AuthMode.handle:
      return (
        <RegisterHandleForm webauthn={false} invitationID={invitationID} />
      );

    case AuthMode.email:
      return <RegisterEmailForm invitationID={invitationID} />;

    case AuthMode.phone:
      return <RegisterPhoneForm />;

    default:
      return null;
  }
}
