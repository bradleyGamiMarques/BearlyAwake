import AuthActionButton from './auth-action-button.component';
import AuthPanelOtpInput from './auth-panel-otp-input.component';
import BackButton from './back-button.component';

type AuthConfirmSignupViewProps = {
  email: string;
  onBack: () => void;
  onConfirm: () => void;
  onResendCode: () => void;
};

const AuthConfirmSignupView = ({
  email,
  onBack,
  onConfirm,
  onResendCode,
}: AuthConfirmSignupViewProps) => {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">Check your email</h3>
        <p>
          We sent a 6-digit code to{' '}
          <span className="font-semibold">{email || 'your email'}</span>. Enter
          it below to verify your account.
        </p>
      </div>

      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          onConfirm();
        }}
      >
        <AuthPanelOtpInput name="code" focusOnMount />
        <AuthActionButton type="submit" variant="primary" className="mt-2">
          Verify account
        </AuthActionButton>
        <AuthActionButton onClick={onResendCode}>Resend code</AuthActionButton>
      </form>
    </div>
  );
};

export default AuthConfirmSignupView;
