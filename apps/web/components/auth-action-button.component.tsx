import type { ButtonHTMLAttributes, ReactNode } from 'react';

type AuthActionButtonProps = {
  children: ReactNode;
} & ButtonHTMLAttributes<HTMLButtonElement>;

const AuthActionButton = ({
  children,
  className = '',
  type = 'button',
  ...buttonProps
}: AuthActionButtonProps) => {
  return (
    <button
      type={type}
      {...buttonProps}
      className={`hover:bg-foreground/10 rounded-full border border-white/20 px-5 py-3 font-semibold text-white transition hover:cursor-pointer ${className}`}
    >
      {children}
    </button>
  );
};

export default AuthActionButton;
