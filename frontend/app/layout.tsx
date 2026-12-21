import type { Metadata, Viewport } from "next";
import "@fontsource-variable/inter";
import "@fontsource/instrument-serif/400.css";
import "@fontsource/instrument-serif/400-italic.css";
import "@fontsource-variable/jetbrains-mono";
import "./globals.css";

const description =
  "Chat and roleplay with community-made AI characters: memory you control, lorebooks and scripts for your worlds, and any LLM you choose.";

export const metadata: Metadata = {
  // Absolute URLs for the og:image / twitter:image file conventions.
  metadataBase: new URL(process.env.NEXT_PUBLIC_SITE_URL ?? "https://kepler-ai-app.vercel.app"),
  title: { default: "Kepler — AI characters that remember your story", template: "%s · Kepler" },
  description,
  applicationName: "Kepler",
  openGraph: { type: "website", siteName: "Kepler", locale: "en_US", title: "Kepler — AI characters that remember your story", description },
  twitter: { card: "summary_large_image", title: "Kepler — AI characters that remember your story", description },
};

export const viewport: Viewport = {
  themeColor: "#101012",
  width: "device-width",
  initialScale: 1,
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body className="min-h-dvh bg-canvas text-ink antialiased">{children}</body>
    </html>
  );
}
