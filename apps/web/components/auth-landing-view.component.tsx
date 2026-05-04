import AuthActionButton from './auth-action-button.component';

type AuthLandingViewProps = {
  onSignIn: () => void;
  onSignUp: () => void;
};

const AuthLandingView = ({ onSignIn, onSignUp }: AuthLandingViewProps) => {
  return (
    <>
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

      <div className="text-foreground-secondary flex items-center gap-3 text-xs">
        <div className="h-px flex-1 bg-white/15" />
        <span>or</span>
        <div className="h-px flex-1 bg-white/15" />
      </div>
      <div className="flex flex-col gap-3">
        <AuthActionButton variant="primary" onClick={onSignIn}>
          Sign in
        </AuthActionButton>
        <AuthActionButton onClick={onSignUp}>
          Create an account
        </AuthActionButton>
      </div>
    </>
  );
};

export default AuthLandingView;
