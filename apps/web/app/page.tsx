import Login from '@/components/login.component';
import MotionProvider from '@/components/motion-provider.component';

export default function Home() {
  return (
    <MotionProvider>
      <header className="bg-background hidden min-h-20 items-center px-6 lg:flex">
        <h1 className="text-foreground text-5xl font-semibold">BearlyAwake</h1>
      </header>
      <Login />
    </MotionProvider>
  );
}
