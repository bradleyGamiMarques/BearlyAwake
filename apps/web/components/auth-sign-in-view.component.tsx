import AuthActionButton from './auth-action-button.component';
import BackButton from './back-button.component';
import TextInput from './text-input.component';

type AuthSignInViewProps = {
  onBack: () => void;
};

const AuthSignInView = ({ onBack }: AuthSignInViewProps) => {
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
        <TextInput
          label="Username"
          name="username"
          type="text"
          autoComplete="username"
          required
        />
        <TextInput
          label="Password"
          name="password"
          type="password"
          autoComplete="current-password"
          required
        />
        <AuthActionButton type="submit" variant="primary" className="mt-2">
          Sign in
        </AuthActionButton>
        <AuthActionButton>Forgot password?</AuthActionButton>
      </form>
    </div>
  );
};

export default AuthSignInView;
