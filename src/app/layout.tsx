import type { Metadata, Viewport } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Hermes",
  description: "La lista di casa: cosa sta finendo, cosa è finito, cosa è stato comprato.",
  appleWebApp: { capable: true, title: "Hermes", statusBarStyle: "default" },
};

export const viewport: Viewport = {
  themeColor: "#2f6b4f",
  width: "device-width",
  initialScale: 1,
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="it">
      <body>{children}</body>
    </html>
  );
}
