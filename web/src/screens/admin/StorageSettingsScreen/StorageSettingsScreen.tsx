"use client";

import { HardDrive, RefreshCw, Usb } from "lucide-react";

import { handle } from "@/api/client";
import {
  useAdminStorageGet,
  useAdminStorageUpdate,
} from "@/api/openapi-client/admin";
import type { AdminStorageVolume } from "@/api/openapi-schema";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { Box, Flex, HStack, Stack, styled } from "@/styled-system/jsx";

import { LoadBar } from "../ServerSettingsScreen/ServerSettingsScreen";
import { formatBytes } from "../ServerSettingsScreen/format";

export function StorageSettingsScreen() {
  const { data, isLoading, mutate } = useAdminStorageGet({
    swr: { refreshInterval: 10_000 },
  });
  const { trigger, isMutating } = useAdminStorageUpdate();

  const external = data?.volumes.filter((v) => !v.primary) ?? [];
  const hostInstalled = data?.host.installed ?? false;

  const setAutomount = async (automount: boolean) => {
    await handle(
      async () => {
        const next = await trigger({ automount });
        await mutate(next, { revalidate: false });
      },
      {
        promiseToast: {
          loading: "Wird gespeichert…",
          success: automount
            ? "Automatisches Einhängen ist an"
            : "Automatisches Einhängen ist aus",
        },
      },
    );
  };

  return (
    <Stack gap="6" width="full">
      <Box borderBottomWidth="thin" borderColor="border.subtle" pb="4">
        <styled.h2 fontSize="xl" fontWeight="bold" color="fg.default">
          Speicher
        </styled.h2>
        <styled.p fontSize="sm" color="fg.muted" mt="1">
          Wo hochgeladene Dateien liegen. Neue Uploads landen auf der externen
          Festplatte, solange sie angesteckt ist und genug Platz hat, sonst auf
          der internen.
        </styled.p>
      </Box>

      <Stack gap="3">
        {data?.volumes.map((v) => (
          <VolumeCard key={v.path} volume={v} />
        ))}
        {!isLoading && external.length === 0 && (
          <styled.p fontSize="sm" color="fg.muted">
            Keine externe Festplatte konfiguriert.
          </styled.p>
        )}
      </Stack>

      <Box
        p="5"
        borderRadius="lg"
        borderWidth="thin"
        borderColor="border.subtle"
        bgColor="bg.default"
      >
        <styled.h3 fontSize="md" fontWeight="bold" color="fg.default" mb="2">
          Externe Festplatte
        </styled.h3>
        <Stack gap="3">
          <Switch
            checked={data?.automount ?? false}
            disabled={!data || isMutating}
            onCheckedChange={({ checked }) => setAutomount(checked)}
          >
            Nach dem Anstecken automatisch einhängen
          </Switch>
          <styled.p fontSize="sm" color="fg.muted">
            Ist der Schalter an, hängt der Server die Platte ein, sobald sie
            wieder angesteckt wird, und Dateien darauf sind sofort wieder
            abrufbar. Ist er aus, geht das nur per{" "}
            <code>sudo bash externe-platte.sh einhaengen</code>. Beim Hochfahren
            des Servers wird sie immer eingehängt. Vor dem Abstecken trotzdem
            auf dem Server <code>sudo bash externe-platte.sh auswerfen</code>{" "}
            ausführen.
          </styled.p>

          <HostStatus
            installed={hostInstalled}
            lastRun={data?.host.last_run}
            result={data?.host.result}
          />

          <HStack>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => mutate()}
              disabled={isLoading}
            >
              <RefreshCw size={16} />
              <span>Aktualisieren</span>
            </Button>
          </HStack>
        </Stack>
      </Box>
    </Stack>
  );
}

function VolumeCard({ volume }: { volume: AdminStorageVolume }) {
  const percent =
    volume.total && volume.used ? (volume.used / volume.total) * 100 : 0;

  return (
    <Flex
      direction="column"
      gap="2"
      p="4"
      borderRadius="lg"
      borderWidth="thin"
      borderColor="border.subtle"
      bgColor="bg.default"
    >
      <Flex alignItems="center" gap="2">
        {volume.primary ? <HardDrive size={18} /> : <Usb size={18} />}
        <styled.span fontWeight="medium" color="fg.default">
          {volume.primary ? "Interne Festplatte" : "Externe Festplatte"}
        </styled.span>
        <styled.span
          ml="auto"
          fontSize="xs"
          fontWeight="medium"
          color={volume.online ? "fg.success" : "fg.error"}
        >
          {volume.online ? "in Betrieb" : "nicht eingehängt"}
        </styled.span>
      </Flex>
      {volume.online ? (
        <>
          <LoadBar percent={percent} />
          <styled.span fontSize="sm" color="fg.muted">
            {formatBytes(volume.used)} von {formatBytes(volume.total)} belegt,{" "}
            {formatBytes(volume.free)} frei
          </styled.span>
        </>
      ) : (
        <styled.span fontSize="sm" color="fg.muted">
          Dateien auf dieser Platte sind gerade nicht abrufbar, neue Uploads
          gehen auf die interne Platte.
        </styled.span>
      )}
      <styled.code fontSize="xs" color="fg.subtle">
        {volume.path}
      </styled.code>
    </Flex>
  );
}

function HostStatus({
  installed,
  lastRun,
  result,
}: {
  installed: boolean;
  lastRun?: string;
  result?: string;
}) {
  if (!installed) {
    return (
      <Box
        p="3"
        borderRadius="md"
        bgColor="bg.subtle"
        fontSize="sm"
        color="fg.default"
      >
        Auf dem Server ist die Automatik noch nicht eingerichtet. Der Schalter
        wirkt erst nach einmal{" "}
        <code>sudo bash externe-platte.sh auto-installieren</code> (oder beim
        Einrichten einer neuen Platte).
      </Box>
    );
  }

  return (
    <styled.p fontSize="sm" color="fg.muted">
      Letzte Rückmeldung vom Server: {result ?? "–"}
      {lastRun &&
        ` (${new Date(lastRun).toLocaleString("de-DE", {
          dateStyle: "short",
          timeStyle: "short",
        })})`}
    </styled.p>
  );
}
