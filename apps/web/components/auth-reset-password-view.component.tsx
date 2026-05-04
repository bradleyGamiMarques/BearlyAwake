import AuthActionButton from './auth-action-button.component';
import AuthPanelOtpInput from './auth-panel-otp-input.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthResetPasswordViewProps = {
  email: string;
  onBack: () => void;
  onResetPassword: () => void;
};

const AuthResetPasswordView = ({
  email,
  onBack,
  onResetPassword,
}: AuthResetPasswordViewProps) => {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">
          Choose a new password
        </h3>
        <p>
          Enter the code we sent to{' '}
          <span className="font-semibold">{email || 'your email'}</span> along
          with your new password.
        </p>
      </div>

      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          onResetPassword();
        }}
      >
        <AuthPanelOtpInput name="code" focusOnMount />
        <AuthPanelTextInput
          label="New password"
          name="password"
          type="password"
          autoComplete="new-password"
          required
        />
        <AuthActionButton type="submit" variant="primary" className="mt-2">
          Reset password
        </AuthActionButton>
      </form>
    </div>
  );
};

export default AuthResetPasswordView;
