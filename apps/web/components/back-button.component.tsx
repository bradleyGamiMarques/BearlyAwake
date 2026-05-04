import type { ButtonHTMLAttributes, ReactNode } from 'react';

type BackButtonProps = {
  children?: ReactNode;
} & ButtonHTMLAttributes<HTMLButtonElement>;

const BackButton = ({
  children = 'Back',
  className = '',
  type = 'button',
  ...buttonProps
}: BackButtonProps) => {
  return (
    <button
      type={type}
      className={`text-foreground text-md inline-flex w-fit shrink items-center gap-2 rounded-full px-3 py-2 font-semibold ring-white/40 transition hover:cursor-pointer hover:bg-white/10 focus-visible:ring-2 focus-visible:outline-none ${className}`}
      {...buttonProps}
    >
      <span
        aria-hidden="true"
        className="block h-2 w-[5px] bg-[url('/chevron-left.svg')] bg-contain bg-center bg-no-repeat"
      />
      <span>{children}</span>
    </button>
  );
};

export default BackButton;
