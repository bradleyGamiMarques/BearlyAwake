import SignInButton from './sign-in-button.component';

const LoginPanel = () => {
  return (
    <section className="flex items-center justify-start p-4">
      <div className="bg-panel-primary flex w-full max-w-md flex-col gap-5 rounded-2xl p-8 shadow-xl ring-1 ring-white/10">
        <div className="space-y-2">
          <h3 className="text-2xl font-bold tracking-tight">
            Sign in or create an account
          </h3>
          <p>
            Form tight-knit communities and chat live about your favorite
            topics.{' '}
          </p>
        </div>

        <div className="flex flex-col gap-3">
          <button
            type="button"
            className="rounded-full bg-white px-5 py-3 font-semibold text-[#1e3a17] transition hover:bg-white/90"
          >
            Continue with Google
          </button>

          <button
            type="button"
            className="rounded-full bg-black px-5 py-3 font-semibold text-white transition hover:bg-black/80"
          >
            Continue with Apple
          </button>
        </div>

        <div className="text-color-foreground-secondary flex items-center gap-3 text-xs">
          <div className="h-px flex-1 bg-white/15" />
          <span>or</span>
          <div className="h-px flex-1 bg-white/15" />
        </div>
        <SignInButton />
      </div>
    </section>
  );
};

export default LoginPanel;
