import type { ButtonHTMLAttributes, ReactNode } from 'react';

type AuthActionButtonVariant = 'primary' | 'secondary';

type AuthActionButtonProps = {
  children: ReactNode;
  variant?: AuthActionButtonVariant;
} & ButtonHTMLAttributes<HTMLButtonElement>;

const variantClasses: Record<AuthActionButtonVariant, string> = {
  primary: 'bg-white text-[#1e3a17] hover:bg-white/90',
  secondary:
    'border border-white/20 text-white hover:bg-foreground/10',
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
      className={`rounded-full px-5 py-3 font-semibold transition hover:cursor-pointer ${variantClasses[variant]} ${className}`}
    >
      {children}
    </button>
  );
};

export default AuthActionButton;
