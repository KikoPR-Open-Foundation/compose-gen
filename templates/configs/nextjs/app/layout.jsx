export const metadata = {
  title: 'Next.js - compose-gen',
  description: 'Starter Next.js app scaffolded by compose-gen',
};

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body style={{ fontFamily: 'system-ui, sans-serif', padding: '2rem' }}>
        {children}
      </body>
    </html>
  );
}
