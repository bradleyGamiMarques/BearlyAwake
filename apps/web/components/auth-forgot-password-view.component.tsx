import AuthActionButton from './auth-action-button.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthForgotPasswordViewProps = {
  onBack: () => void;
  onRequestCode: (email: string) => void;
};

const AuthForgotPasswordView = ({
  onBack,
  onRequestCode,
}: AuthForgotPasswordViewProps) => {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">Reset password</h3>
        <p>
          Enter the email tied to your account and we&apos;ll send you a code
          to reset your password.
        </p>
      </div>

      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          const formData = new FormData(event.currentTarget);
          onRequestCode(String(formData.get('email') ?? ''));
        }}
      >
        <AuthPanelTextInput
          label="Email"
          name="email"
          type="email"
          autoComplete="email"
          required
        />
        <AuthActionButton type="submit" variant="primary" className="mt-2">
          Send reset code
        </AuthActionButton>
      </form>
    </div>
  );
};

export default AuthForgotPasswordView;
