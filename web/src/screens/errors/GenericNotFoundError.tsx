import { UnreadyBanner } from "@/components/site/Unready";

import { LinkButton } from "@/components/ui/link-button";
import { Trans } from "@/lib/i18n";
import { UsageNotFound } from "@/lib/usage/UsageTracker";
import { VStack } from "@/styled-system/jsx";

export function GenericNotFoundError() {
  return (
    <VStack p="4" h="dvh" justify="center">
      <UsageNotFound />
      <VStack maxW="sm" minH="60" gap="8">
        <UnreadyBanner error="The link to this page did not lead anywhere." />
        <LinkButton variant="subtle" href="/">
          <Trans path="errors.backToHome" />
        </LinkButton>
      </VStack>
    </VStack>
  );
}
