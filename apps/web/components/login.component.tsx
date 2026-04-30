import Image from 'next/image';

import LoginHeader from './login-header.component';
import LoginPanel from './login-panel.component';

const Login = () => {
  return (
    <div className="bg-background grid min-h-screen grid-cols-1 grid-rows-[auto_1fr] lg:grid-cols-[1fr_minmax(420px,48vw)] lg:grid-rows-[1fr_auto_auto_1fr]">
      <LoginHeader />

      <section
        className="hidden lg:col-start-1 lg:row-start-3 lg:flex lg:items-center lg:justify-center"
        aria-label="BearlyAwake illustration"
      >
        <div className="relative h-[420px] w-[420px] overflow-hidden rounded-full shadow-[0_0_40px_rgba(254,250,224,0.20)]">
          <Image
            src="/polarbear.jpg"
            alt=""
            fill
            priority
            sizes="420px"
            className="object-cover"
          />
        </div>
      </section>

      <section className="row-start-2 flex w-full items-center justify-center px-4 py-8 lg:col-start-2 lg:row-start-3 lg:h-full lg:items-stretch lg:justify-start lg:px-8 lg:py-0">
        <div className="flex w-full max-w-md flex-col items-center gap-6 lg:h-full">
          <div className="lg:hidden">
            <p className="text-foreground text-5xl font-semibold tracking-tight">
              BearlyAwake
            </p>
          </div>

          <LoginPanel />
        </div>
      </section>
    </div>
  );
};

export default Login;
