const ROUTES: Record<string, string> = {
  "/": "Startseite",
  "/t": "Alle Themen",
  "/t/[thread]": "Themen",
  "/d": "Kategorien",
  "/d/[category]": "Kategorie-Seiten",
  "/l": "Wiki",
  "/l/[page]": "Wiki-Seiten",
  "/l/versions": "Wiki-Versionen",
  "/new": "Beitrag schreiben",
  "/drafts": "Entwürfe",
  "/search": "Suche",
  "/notifications": "Benachrichtigungen",
  "/settings": "Einstellungen",
  "/suggestions": "Vorschläge",
  "/tags": "Tags",
  "/tags/[tag]": "Tag-Seiten",
  "/m": "Mitglieder",
  "/m/[member]": "Profile",
  "/c": "Sammlungen",
  "/c/[collection]": "Einzelne Sammlungen",
  "/links": "Links",
  "/links/[link]": "Einzelne Links",
  "/drive": "Drive",
  "/drive/[folder]": "Drive-Ordner",
  "/flohmarkt": "Flohmarkt",
  "/flohmarkt/new": "Inserat aufgeben",
  "/flohmarkt/[listing]": "Inserate",
  "/flohmarkt/[listing]/edit": "Inserat bearbeiten",
  "/gedankenprotokolle": "Gedankenprotokolle",
  "/gedankenprotokolle/[survey]": "Einzelne Protokolle",
  "/access": "Zugänge",
  "/admin": "Administration",
  "/admin/tags": "Tag-Verwaltung",
  "/admin/statistik": "Statistik",
  "/reports": "Meldungen",
  "/roles": "Rollen",
  "/queue": "Prüfliste",
  "/trash": "Papierkorb",
  "/robots": "Robots",
  "/impressum": "Impressum",
  "/login": "Anmelden",
  "/register": "Registrieren",
  "/password-reset": "Passwort zurücksetzen",
  "/invitation": "Einladungen",
  "/auth": "Bestätigungen",
  "/oauth": "Externe Anmeldung",
  other: "Andere Seiten",
};

const DEVICES: Record<string, string> = {
  mobile: "Handy",
  tablet: "Tablet",
  desktop: "Computer",
};

const MODES: Record<string, string> = {
  app: "Als App installiert",
  browser: "Im Browser",
};

const FILE_TYPES: Record<string, string> = {
  pdf: "PDF",
  image: "Bilder",
  video: "Videos",
  audio: "Audio",
  document: "Textdokumente",
  presentation: "Präsentationen",
  spreadsheet: "Tabellen",
  archive: "Archive",
  text: "Reiner Text",
  other: "Sonstige",
};

const LOGINS: Record<string, string> = {
  password: "Benutzername und Passwort",
  email_password: "E-Mail und Passwort",
  email_code: "Code per E-Mail",
  phone: "Code per SMS",
  passkey: "Passkey",
};

const ACTIONS: Record<string, string> = {
  thread_deleted: "Thema gelöscht",
  thread_reply_deleted: "Antwort gelöscht",
  account_suspended: "Konto gesperrt",
  account_unsuspended: "Konto entsperrt",
  account_content_purged: "Alle Inhalte entfernt",
  moderation_note_created: "Notiz angelegt",
  moderation_note_deleted: "Notiz gelöscht",
  account_warned: "Verwarnung ausgesprochen",
  account_warning_updated: "Verwarnung geändert",
  account_warning_deleted: "Verwarnung zurückgenommen",
  account_password_reset_token_issued: "Link für neues Passwort erstellt",
  account_password_reset_email_sent: "Mail für neues Passwort verschickt",
  access_grant_updated: "Zugang geändert",
  access_pass_updated: "Zugangsart geändert",
};

const REPORTED: Record<string, string> = {
  post: "Beiträge",
  thread: "Themen",
  reply: "Antworten",
  node: "Wiki-Seiten",
  collection: "Sammlungen",
  profile: "Mitglieder",
  event: "Termine",
  listing: "Inserate",
};

const FEATURES: Record<string, string> = {
  thread_summary: "Zusammenfassung von Themen",
  pdf_summary: "Zusammenfassung von PDFs",
  tag_suggestion: "Vorschläge für Tags",
  tag_meanings: "Beschreibung von Tags",
  semester_suggestion: "Vorschlag fürs Semester",
  library_content: "Wiki: Inhalt",
  library_tags: "Wiki: Tags",
  library_title: "Wiki: Titel",
  robot_naming: "Robots: Gesprächstitel",
  other: "Sonstiges",
};

export function reportedLabel(kind: string): string {
  return REPORTED[kind] ?? kind;
}

export function featureLabel(feature: string): string {
  return FEATURES[feature] ?? feature;
}

export function fileTypeLabel(type: string | undefined): string {
  return FILE_TYPES[type ?? "other"] ?? "Sonstige";
}

export function routeLabel(route: string): string {
  return ROUTES[route] ?? route;
}

export function semesterLabel(key: string): string {
  if (key === "unknown") return "Nicht angegeben";
  if (key === "finished") return "Studium beendet";
  return `${key}. Semester`;
}

export function semesterOrder(key: string): number {
  if (key === "finished") return 1000;
  if (key === "unknown") return 1001;
  return Number(key);
}

export function keyLabel(dimension: string, key: string): string {
  switch (dimension) {
    case "label":
      return ACTIONS[key] ?? LOGINS[key] ?? key;
    case "route":
    case "entry":
      return ROUTES[key] ?? key;
    case "path":
      return key.split(">").map(routeLabel).join(" → ");
    case "device":
      return DEVICES[key] ?? (key || "Unbekannt");
    case "mode":
      return MODES[key] ?? key;
    case "semester":
      return semesterLabel(key);
    case "thread":
      return "Gelöschtes oder verborgenes Thema";
    case "node":
      return key;
    case "category":
      return "Gelöschte oder verborgene Kategorie";
    case "listing":
      return "Gelöschtes Inserat";
    default:
      return key || "Unbekannt";
  }
}
