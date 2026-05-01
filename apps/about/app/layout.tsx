import AboutHeader from '@/components/about-header.component';
import type { Metadata } from 'next';
import { Lato, Roboto } from 'next/font/google';

import './globals.css';

const lato = Lato({
  weight: ['100', '300', '400', '700', '900'],
  subsets: ['latin'],
  display: 'swap',
  variable: '--font-lato',
  fallback: ['Roboto'],
});

const roboto = Roboto({
  weight: ['100', '300', '400', '700', '900'],
  subsets: ['latin'],
  display: 'swap',
  variable: '--font-roboto',
  fallback: ['Helvetica'],
});

export const viewport = {
  width: 'device-width',
  initialScale: 1,
};

export const metadata: Metadata = {
  title: 'About Us | BearlyAwake',
  description:
    "Discover the mission behind BearlyAwake. Explore our features and see how we're building tight-knit communities through live chat",
  openGraph: {
    title: 'About BearlyAwake',
    description:
      'BearlyAwake turns live chat into searchable, lasting community',
    siteName: 'BearlyAwake',
    locale: 'en_US',
    type: 'website',
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`${lato.variable} ${roboto.variable} h-full antialiased`}
    >
      <body className="flex min-h-full flex-col">
        <AboutHeader />
        {children}
      </body>
    </html>
  );
}
