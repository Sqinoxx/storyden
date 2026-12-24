import type { Metadata, Viewport } from "next";
import { PropsWithChildren } from "react";

import { getColourAsHex } from "@/utils/colour";

import { inter } from "@/app/fonts";
import { serverEnvironment } from "@/config";
import { serverBuildInfo } from "@/lib/build-info";
import { getSettings } from "@/lib/settings/settings-server";
import { buildThemeCSS } from "@/lib/settings/theme-css";
import { getIconURL } from "@/utils/icon";

import "./global.css";

import { Providers } from "./providers";

const { API_ADDRESS, WEB_ADDRESS } = serverEnvironment();
const BUILD_INFO = JSON.stringify(serverBuildInfo() ?? null);

export default async function RootLayout({ children }: PropsWithChildren) {
  const settings = await getSettings();

  return (
    <html lang="de" suppressHydrationWarning className={inter.variable}>
      <head>
        {/*
          NOTE: Because the browser side does not support dynamic environment
          variables (obviously, it's a browser script) we hack around Next.js'
          build-time variables by providing a direct reference to these inside
          the window object. This allows us to set the API/frontend addresses
          without rebuilding the entire app.
        */}
        <script dangerouslySetInnerHTML={{
          __html: `
          window.__storyden__ = {"API_ADDRESS":"${API_ADDRESS}", "WEB_ADDRESS":"${WEB_ADDRESS}", "source": "script", "build": ${BUILD_INFO}};
          console.log("set up window config", window.__storyden__);
        `}} />

        {/* Theme init: set dark/light class and light mode preset before first paint to prevent flash of wrong theme */}
        <script dangerouslySetInnerHTML={{
          __html: `(function(){try{var s=localStorage.getItem('storyden-theme');var t=(s==='dark'||s==='light')?s:(s==='system'?(window.matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light'):'dark');document.documentElement.classList.add(t);var w=localStorage.getItem('storyden-warmth');if(w!==null){document.documentElement.style.setProperty('--color-warmth',w);}var p=localStorage.getItem('storyden-light-preset');if(p!==null){document.documentElement.setAttribute('data-light-preset',p);}var bg=localStorage.getItem('storyden-light-bg-style');if(bg!==null&&bg!=='default'){document.documentElement.setAttribute('data-light-bg',bg);}}catch(e){document.documentElement.classList.add('dark');}})();`
        }} />



        <style
          dangerouslySetInnerHTML={{
            __html: buildThemeCSS(settings.accent_colour),
          }}
        />

        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: buildStructuredData(settings.title, settings.description),
          }}
        />
      </head>

      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}

export async function generateViewport(): Promise<Viewport> {
  const settings = await getSettings();

  const themeColour = getColourAsHex(settings.accent_colour);

  return {
    themeColor: themeColour,
    colorScheme: "light dark",
    viewportFit: "cover",
  };
}

export async function generateMetadata(): Promise<Metadata> {
  const settings = await getSettings();

  const iconURL = getIconURL("512x512");

  const canonical = WEB_ADDRESS;

  // TODO: Add another settings field for this.
  const title = `${settings.title} | ${settings.description}`;

  return {
    manifest: "/manifest.json",
    metadataBase: new URL(canonical),
    title: title,
    description: settings.description,
    applicationName: settings.title,
    openGraph: {
      type: "website",
      siteName: settings.title,
      locale: "de_DE",
    },
    icons: {
      icon: iconURL,
      shortcut: iconURL,
      apple: iconURL,
    },
    appleWebApp: {
      capable: true,
      title: title,
      statusBarStyle: "black-translucent",
      startupImage: iconURL,
    },
  };
}

function buildStructuredData(name: string, description: string) {
  const url = new URL("/", WEB_ADDRESS).toString();
  const data = {
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "WebSite",
        "@id": `${url}#website`,
        url,
        name,
        description,
        inLanguage: "de-DE",
        publisher: { "@id": `${url}#organization` },
      },
      {
        "@type": "Organization",
        "@id": `${url}#organization`,
        name,
        url,
        logo: getIconURL("512x512"),
      },
    ],
  };

  return JSON.stringify(data).replace(/</g, "\\u003c");
}
