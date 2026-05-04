import BackButton from './back-button.component';

type AuthCreateAccountViewProps = {
  onBack: () => void;
};

const AuthCreateAccountView = ({ onBack }: AuthCreateAccountViewProps) => {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />
    </div>
  );
};
export default AuthCreateAccountView;
