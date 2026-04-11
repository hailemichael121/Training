import "./globals.css";

export const metadata = {
  title: "Telecom Execution Engine",
  description: "Mini Asterisk, FreeSWITCH, and SignalWire mental model in one dashboard.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}
