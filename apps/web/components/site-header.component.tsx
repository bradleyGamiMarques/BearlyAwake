import Link from 'next/link';

import { signOutAction } from '@/lib/auth-actions';
import { getSession } from '@/lib/dal';

// Global site header. Server component — reads getSession() so a single
// render-pass cookie read drives both the header UI and any session-aware
// content on the page below. The sign-out form posts directly to the
// signOutAction Server Action; no client JS needed.
const SiteHeader = async () => {
  const session = await getSession();

  return (
    <header className="bg-background-primary flex items-center justify-between px-6 py-4">
      <Link href="/" className="text-foreground-primary text-2xl font-semibold">
        BearlyAwake
      </Link>

      {session ? (
        <div className="flex items-center gap-4">
          <span className="text-foreground-secondary text-sm">{session.email}</span>
          <form action={signOutAction}>
            <button
              type="submit"
              className="text-foreground-primary rounded-md border border-white/20 px-3 py-1 text-sm hover:bg-white/10"
            >
              Sign out
            </button>
          </form>
        </div>
      ) : (
        <Link
          href="/login"
          className="text-foreground-primary rounded-md border border-white/20 px-3 py-1 text-sm hover:bg-white/10"
        >
          Sign in
        </Link>
      )}
    </header>
  );
};

export default SiteHeader;
