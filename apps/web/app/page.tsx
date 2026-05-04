import LoginMotionProvider from '@/components/login-motion-provider.component';
import Login from '@/components/login.component';

export default function Home() {
  return (
    <LoginMotionProvider>
      <Login />
    </LoginMotionProvider>
  );
}
