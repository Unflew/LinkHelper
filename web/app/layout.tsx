import type { Metadata } from "next";
import type { ReactNode } from "react";
import "@/_app/styles/globals.css";

export const metadata: Metadata = {
  title: "Link Helper",
  description: "Хранение ссылок для последующего чтения",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return <html lang="ru"><body>{children}</body></html>;
}
