export const metadata = { title: "hearth span" };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body style={{ fontFamily: "Georgia, serif", margin: "2rem auto", maxWidth: 680 }}>{children}</body>
    </html>
  );
}
