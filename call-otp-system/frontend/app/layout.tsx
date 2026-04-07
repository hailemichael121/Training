export const metadata = {
  title: 'Call OTP System',
  description: 'Generate and verify OTPs via call',
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}