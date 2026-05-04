import AuthActionButton from './auth-action-button.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthCreateAccountViewProps = {
  onBack: () => void;
  onSignIn: () => void;
  onSubmit: (email: string) => void;
};

const AuthCreateAccountView = ({
  onBack,
  onSignIn,
  onSubmit,
}: AuthCreateAccountViewProps) => {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">
          Welcome to BearlyAwake
        </h3>
        <p>We&apos;re excited to meet you!</p>
      </div>

      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          const formData = new FormData(event.currentTarget);
          onSubmit(String(formData.get('email') ?? ''));
        }}
      >
        <AuthPanelTextInput
          label="Email"
          name="email"
          type="email"
          autoComplete="email"
          required
        />
        <AuthPanelTextInput
          label="Password"
          name="password"
          type="password"
          autoComplete="new-password"
          required
        />
        <AuthActionButton type="submit" variant="primary" className="mt-2">
          Create account
        </AuthActionButton>
      </form>

      <div className="text-foreground-secondary flex items-center gap-3 text-xs">
        <div className="h-px flex-1 bg-white/15" />
        <span>or</span>
        <div className="h-px flex-1 bg-white/15" />
      </div>

      <p className="text-center text-sm">
        Already have an account?{' '}
        <button
          type="button"
          onClick={onSignIn}
          className="rounded font-semibold underline underline-offset-2 hover:cursor-pointer focus-visible:ring-2 focus-visible:ring-white/40 focus-visible:outline-none"
        >
          Sign in
        </button>
      </p>
    </div>
  );
};

export default AuthCreateAccountView;
