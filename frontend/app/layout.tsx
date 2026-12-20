import type { Metadata, Viewport } from "next";
import "@fontsource-variable/inter";
import "@fontsource/instrument-serif/400.css";
import "@fontsource/instrument-serif/400-italic.css";
import "@fontsource-variable/jetbrains-mono";
import "./globals.css";

const description =
  "Chat dan roleplay dengan karakter AI buatan komunitas: memori yang bisa kamu atur, lorebook dan script untuk dunia ceritamu, dan model LLM pilihanmu sendiri.";

export const metadata: Metadata = {
  // Absolute URLs for the og:image / twitter:image file conventions.
  metadataBase: new URL(process.env.NEXT_PUBLIC_SITE_URL ?? "https://kepler-web-pied.vercel.app"),
  title: { default: "Kepler — karakter AI yang ingat ceritamu", template: "%s · Kepler" },
  description,
  applicationName: "Kepler",
  openGraph: { type: "website", siteName: "Kepler", locale: "id_ID", title: "Kepler — karakter AI yang ingat ceritamu", description },
  twitter: { card: "summary_large_image", title: "Kepler — karakter AI yang ingat ceritamu", description },
};

export const viewport: Viewport = {
  themeColor: "#101012",
  width: "device-width",
  initialScale: 1,
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="id">
      <body className="min-h-dvh bg-canvas text-ink antialiased">{children}</body>
    </html>
  );
}
