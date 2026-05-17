import Link from 'next/link';

import { getSession } from '@/lib/dal';

import AuthSignOutButton from './auth-sign-out-button.component';

// Site-wide top bar. Server Component so it can read the session and
// render the auth-affordance switch (sign-out vs sign-in) without a
// client round-trip. getSession is cached per request, so reading it
// here and again in the page costs one lookup, not two.
const SiteHeader = async () => {
  const session = await getSession();

  return (
    <header className="bg-background-primary text-foreground-primary flex h-16 items-center justify-between px-6">
      <Link href="/" className="text-2xl font-bold tracking-tight">
        BearlyAwake
      </Link>
      <nav>
        {session ? (
          <AuthSignOutButton />
        ) : (
          <Link
            href="/login"
            className="text-foreground-primary rounded-full border border-white/20 px-5 py-3 font-semibold transition hover:bg-white/10"
          >
            Sign in
          </Link>
        )}
      </nav>
    </header>
  );
};

export default SiteHeader;
