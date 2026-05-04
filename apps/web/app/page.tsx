import { cookies } from 'next/headers';

import LoginMotionProvider from '@/components/login-motion-provider.component';
import Login from '@/components/login.component';

const FIRST_VISIT_COOKIE = 'login-animated';

export default async function Home() {
  const cookieStore = await cookies();
  const isFirstVisit = !cookieStore.has(FIRST_VISIT_COOKIE);

  return (
    <LoginMotionProvider isFirstVisit={isFirstVisit}>
      <Login />
    </LoginMotionProvider>
  );
}
