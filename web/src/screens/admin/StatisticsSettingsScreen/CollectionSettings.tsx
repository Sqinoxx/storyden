"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm, useWatch } from "react-hook-form";
import { z } from "zod";

import { handle } from "@/api/client";
import {
  adminStatisticsCollectionDelete,
  useAdminSettingsGet,
  useAdminStatisticsCollectionGet,
} from "@/api/openapi-client/admin";
import {
  Permission,
  StatisticsCollectionPart,
  StatisticsCollectionScope,
  StatisticsServiceSettings,
} from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { ConfirmButton } from "@/components/access/manage/ConfirmButton";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormHelperText } from "@/components/ui/form/FormHelperText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { NumberInputField } from "@/components/ui/form/NumberInputField";
import { Switch } from "@/components/ui/switch";
import { useSettingsMutation } from "@/lib/settings/mutation";
import {
  Box,
  CardBox,
  Grid,
  LStack,
  WStack,
  styled,
} from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";
import { hasPermission } from "@/utils/permissions";

import { formatNumber } from "./format";
import { StatSection } from "./layout";

const RETENTION = z.number().int().min(7).max(3650);

const FormSchema = z.object({
  enabled: z.boolean(),
  pages: z.boolean(),
  activity: z.boolean(),
  devices: z.boolean(),
  search: z.boolean(),
  files: z.boolean(),
  notifications: z.boolean(),
  logins: z.boolean(),
  ai: z.boolean(),
  performance: z.boolean(),
  server: z.boolean(),
  include_team: z.boolean(),
  raw_retention_days: RETENTION,
  activity_retention_days: RETENTION,
});
type Form = z.infer<typeof FormSchema>;

const DEFAULTS: Form = {
  enabled: true,
  pages: true,
  activity: true,
  devices: true,
  search: true,
  files: true,
  notifications: true,
  logins: true,
  ai: true,
  performance: true,
  server: true,
  include_team: false,
  raw_retention_days: 90,
  activity_retention_days: 400,
};

type Toggle = {
  name: Exclude<
    keyof Form,
    "enabled" | "raw_retention_days" | "activity_retention_days"
  >;
  label: string;
  help: string;
};

const TOGGLES: Toggle[] = [
  {
    name: "pages",
    label: "Seitenaufrufe",
    help: "Welche Seiten geöffnet und wie lange sie gelesen werden, Herkunft und Wege durchs Forum. Ohne Namen.",
  },
  {
    name: "activity",
    label: "Aktivität pro Mitglied",
    help: "Wann und wie lange jemand pro Tag da war. Mit Mitglied verknüpft, aber ohne gelesene Seiten.",
  },
  {
    name: "devices",
    label: "Geräte",
    help: "Handy, Tablet oder Computer, Browser, System und ob das Forum als App läuft.",
  },
  {
    name: "search",
    label: "Suchbegriffe",
    help: "Wonach gesucht wird und was keine Treffer hat. Ohne Namen, E-Mail-Adressen und Nummern werden ausgeblendet.",
  },
  {
    name: "files",
    label: "Dateien",
    help: "Vorschauen und Downloads pro Datei. Ohne Namen.",
  },
  {
    name: "notifications",
    label: "Benachrichtigungen",
    help: "Wie viele zugestellt, gelesen und angetippt werden.",
  },
  {
    name: "logins",
    label: "Anmeldungen",
    help: "Anmeldewege, Fehlversuche und Sperren als reine Anzahl.",
  },
  {
    name: "ai",
    label: "KI-Funktionen",
    help: "Wie oft und wie lange sie laufen. Ohne Eingaben und Antworten.",
  },
  {
    name: "performance",
    label: "Ladezeiten",
    help: "Wie schnell Seiten bei den Leuten wirklich erscheinen.",
  },
  {
    name: "server",
    label: "Server-Verlauf",
    help: "Auslastung pro Stunde, bleibt auch nach einem Neustart erhalten.",
  },
  {
    name: "include_team",
    label: "Admins mitzählen",
    help: "Normalerweise bleiben Admins bei Seitenaufrufen, Suchen und Dateien außen vor, damit sie die Zahlen nicht verfälschen.",
  },
];

// This renders long after the browser looked for the anchor.
function scrollToHash(element: HTMLElement | null) {
  if (element && window.location.hash === `#${element.id}`) {
    element.scrollIntoView();
  }
}

export function CollectionSettings() {
  const session = useSession();
  const allowed = hasPermission(session, Permission.MANAGE_SETTINGS);
  const { data } = useAdminSettingsGet({ swr: { enabled: allowed } });

  if (!allowed || !data) return null;

  return (
    <Box id="erfassung" ref={scrollToHash}>
      <StatSection
        title="Datenerfassung"
        description="Was für die Statistik gesammelt wird und wie lange. Es werden keine IP-Adressen gespeichert und keine Cookies gesetzt."
      >
        <CollectionForm settings={data.services?.statistics} />
        <CollectionStatus
          canDelete={hasPermission(session, Permission.ADMINISTRATOR)}
        />
      </StatSection>
    </Box>
  );
}

function CollectionForm({
  settings,
}: {
  settings: StatisticsServiceSettings | undefined;
}) {
  const { revalidate, updateSettings } = useSettingsMutation();
  const status = useAdminStatisticsCollectionGet();
  const form = useForm<Form>({
    mode: "onTouched",
    resolver: zodResolver(FormSchema),
    defaultValues: { ...DEFAULTS, ...settings },
  });
  const enabled = useWatch({ control: form.control, name: "enabled" });

  const onSubmit = form.handleSubmit(async (statistics) => {
    await handle(
      async () => {
        await updateSettings({ services: { statistics } });
        form.reset(statistics);
      },
      {
        promiseToast: {
          loading: "Einstellungen werden gespeichert…",
          success: "Einstellungen gespeichert",
        },
        cleanup: async () => {
          await Promise.all([revalidate(), status.mutate()]);
        },
      },
    );
  });

  return (
    <styled.form width="full" onSubmit={onSubmit}>
      <CardBox className={lstack()} gap="5">
        <WStack>
          <Controller
            control={form.control}
            name="enabled"
            render={({ field }) => (
              <Switch
                checked={field.value}
                onCheckedChange={({ checked }) => field.onChange(checked)}
              >
                Daten für die Statistik sammeln
              </Switch>
            )}
          />
          <Button
            type="submit"
            size="sm"
            loading={form.formState.isSubmitting}
            disabled={!form.formState.isDirty}
          >
            Speichern
          </Button>
        </WStack>

        <Grid width="full" columns={{ base: 1, md: 2 }} gap="4">
          {TOGGLES.map(({ name, label, help }) => (
            <FormControl key={name}>
              <Controller
                control={form.control}
                name={name}
                render={({ field }) => (
                  <Switch
                    checked={field.value}
                    disabled={!enabled}
                    onCheckedChange={({ checked }) => field.onChange(checked)}
                  >
                    {label}
                  </Switch>
                )}
              />
              <FormHelperText>{help}</FormHelperText>
            </FormControl>
          ))}
        </Grid>

        <Grid width="full" columns={{ base: 1, md: 2 }} gap="4">
          <FormControl>
            <FormLabel>Einzelne Ereignisse aufbewahren (Tage)</FormLabel>
            <NumberInputField
              control={form.control}
              name="raw_retention_days"
              min={7}
              max={3650}
            />
            <FormHelperText>
              Danach bleiben nur die Tagessummen, die keine Person betreffen.
            </FormHelperText>
          </FormControl>
          <FormControl>
            <FormLabel>Aktivität pro Mitglied aufbewahren (Tage)</FormLabel>
            <NumberInputField
              control={form.control}
              name="activity_retention_days"
              min={7}
              max={3650}
            />
            <FormHelperText>
              400 Tage reichen für einen Vergleich mit dem Vorjahr.
            </FormHelperText>
          </FormControl>
        </Grid>
      </CardBox>
    </styled.form>
  );
}

function CollectionStatus({ canDelete }: { canDelete: boolean }) {
  const { data, mutate } = useAdminStatisticsCollectionGet();
  if (!data) return null;

  async function remove(scope: StatisticsCollectionScope) {
    await handle(() => adminStatisticsCollectionDelete({ scope }), {
      promiseToast: { loading: "Wird gelöscht…", success: "Daten gelöscht" },
      cleanup: async () => {
        await mutate();
      },
    });
  }

  return (
    <CardBox className={lstack()} gap="4">
      <Grid width="full" columns={{ base: 2, md: 4 }} gap="4">
        <StoredPart label="Ereignisse" part={data.events} />
        <StoredPart label="Aktivitätstage" part={data.activity} />
        <StoredPart label="Tagessummen" part={data.counters} />
        <StoredPart label="Server-Stunden" part={data.server} />
      </Grid>

      {canDelete && (
        <LStack gap="2">
          <styled.p fontSize="sm" color="fg.muted">
            Gelöschte Daten lassen sich nicht wiederherstellen. Zahlen aus
            Themen, Antworten und Mitgliedern werden neu berechnet.
          </styled.p>
          <WStack flexWrap="wrap" justifyContent="start" gap="2">
            <ConfirmButton
              variant="subtle"
              confirmLabel="Ereignisse endgültig löschen"
              onConfirm={() => remove("raw_events")}
            >
              Ereignisse löschen
            </ConfirmButton>
            <ConfirmButton
              variant="subtle"
              confirmLabel="Aktivität endgültig löschen"
              onConfirm={() => remove("member_activity")}
            >
              Aktivität pro Mitglied löschen
            </ConfirmButton>
            <ConfirmButton
              variant="subtle"
              confirmLabel="Wirklich alles löschen"
              onConfirm={() => remove("everything")}
            >
              Alles löschen
            </ConfirmButton>
          </WStack>
        </LStack>
      )}
    </CardBox>
  );
}

function StoredPart({
  label,
  part,
}: {
  label: string;
  part: StatisticsCollectionPart;
}) {
  return (
    <LStack gap="0">
      <styled.span fontSize="xs" color="fg.muted">
        {label}
      </styled.span>
      <styled.span fontWeight="semibold" fontVariantNumeric="tabular-nums">
        {formatNumber(part.count)}
      </styled.span>
      <styled.span fontSize="xs" color="fg.subtle">
        {part.since
          ? `seit ${new Date(`${part.since}T12:00:00`).toLocaleDateString("de-DE")}`
          : "noch keine Daten"}
      </styled.span>
    </LStack>
  );
}
