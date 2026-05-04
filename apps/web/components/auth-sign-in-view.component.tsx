import AuthActionButton from './auth-action-button.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthSignInViewProps = {
  onBack: () => void;
  onForgotPassword: () => void;
};

const AuthSignInView = ({
  onBack,
  onForgotPassword,
}: AuthSignInViewProps) => {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">Welcome back</h3>
        <p>We&apos;re excited you&apos;re here!</p>
      </div>

      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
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
          autoComplete="current-password"
          required
        />
        <AuthActionButton type="submit" variant="primary" className="mt-2">
          Sign in
        </AuthActionButton>
        <AuthActionButton onClick={onForgotPassword}>
          Forgot password?
        </AuthActionButton>
      </form>
    </div>
  );
};

export default AuthSignInView;
