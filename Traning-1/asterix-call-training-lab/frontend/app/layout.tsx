import "./globals.css";
import type { ReactNode } from "react";

export const metadata = {
  title: "Mobile Call Simulator",
  description: "Minimal phone simulator for the Go and Asterisk training backend.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
