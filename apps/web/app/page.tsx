import Link from 'next/link';

import SiteHeader from '@/components/site-header.component';
import { getSession } from '@/lib/dal';

// Public home placeholder. Reddit-style: anyone can browse without an
// account, sign-in is only required to write. Replace with the real feed
// once feed UI ships; SiteHeader handles the sign-in / signed-in switch
// in the top bar.
export default async function Home() {
  const session = await getSession();

  return (
    <>
      <SiteHeader />
      <main className="bg-background-primary text-foreground-primary min-h-[calc(100vh-4rem)] px-6 py-12">
        <div className="mx-auto max-w-2xl">
          <h2 className="text-4xl font-bold tracking-tight">Welcome to BearlyAwake</h2>

          {session ? (
            <p className="text-foreground-secondary mt-4 text-lg">
              Signed in as {session.email}. The feed will live here.
            </p>
          ) : (
            <p className="text-foreground-secondary mt-4 text-lg">
              Browse anonymously. To post or comment,{' '}
              <Link href="/login" className="text-foreground-primary underline">
                sign in
              </Link>
              .
            </p>
          )}
        </div>
      </main>
    </>
  );
}
