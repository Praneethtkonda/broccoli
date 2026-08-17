import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "ProjectBrocolli Next.js App",
  description: "A Next.js application scaffolded by ProjectBrocolli"
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="en"><body>{children}</body></html>;
}
