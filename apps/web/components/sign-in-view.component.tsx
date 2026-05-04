import BackButton from './back-button.component';

type SignInViewProps = {
  onBack: () => void;
  // onSignIn: () => void;
};

const SignInView = ({ onBack }: SignInViewProps) => {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-6">
      <BackButton className="-ml-3" onClick={onBack} />
    </div>
  );
};

export default SignInView;
