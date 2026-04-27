import Image from 'next/image';

import LoginHeader from './login-header.component';
import LoginPanel from './login-panel.component';

const Login = () => {
  return (
    <div className="bg-background grid min-h-screen grid-cols-[1fr_minmax(420px,48vw)] grid-rows-[1fr_auto_auto_1fr]">
      <LoginHeader />
      <section
        className="col-start-1 row-start-3 flex items-center justify-center"
        aria-label="BearlyAwake illustration"
      >
        <div className="relative h-[420px] w-[420px] overflow-hidden rounded-full">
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

      <section className="col-start-2 row-start-3 flex items-start justify-start px-4">
        <LoginPanel />
      </section>
    </div>
  );
};

export default Login;
