import type { ButtonHTMLAttributes, ReactNode } from 'react';

type AuthActionButtonVariant = 'primary' | 'secondary';

type AuthActionButtonProps = {
  children: ReactNode;
  variant?: AuthActionButtonVariant;
} & ButtonHTMLAttributes<HTMLButtonElement>;

// Per-variant disabled hover suppression: keeps the base background under
// the cursor when the button is disabled so the hover-darken doesn't fire
// over a faded button (which reads as a half-pressed state).
const variantClasses: Record<AuthActionButtonVariant, string> = {
  primary: 'bg-white text-[#1e3a17] hover:bg-white/90 disabled:hover:bg-white',
  secondary:
    'border border-white/20 text-white hover:bg-foreground/10 disabled:hover:bg-transparent',
};

const AuthActionButton = ({
  children,
  className = '',
  type = 'button',
  variant = 'secondary',
  ...buttonProps
}: AuthActionButtonProps) => {
  return (
    <button
      type={type}
      {...buttonProps}
      className={`rounded-full px-5 py-3 font-semibold transition hover:cursor-pointer disabled:cursor-not-allowed disabled:opacity-50 ${variantClasses[variant]} ${className}`}
    >
      {children}
    </button>
  );
};

export default AuthActionButton;
