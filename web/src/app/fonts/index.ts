import localFont from "next/font/local";

export const inter = localFont({
  src: [
    { path: "static/InterVariable.woff2", weight: "100 900", style: "normal" },
    { path: "static/InterVariable-Italic.woff2", weight: "100 900", style: "italic" },
  ],
  preload: true,
  variable: "--font-inter",
});
