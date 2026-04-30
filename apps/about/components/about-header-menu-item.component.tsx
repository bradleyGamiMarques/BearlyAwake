'use client';

import type { ReactNode } from 'react';

type AboutHeaderMenuItemProps = {
  label: string;
  href?: string;
  isOpen?: boolean;
  isExpandable?: boolean;
  children?: ReactNode;
  onClick?: () => void;
};

const AboutHeaderMenuItem = ({
  label,
  href,
  isOpen = false,
  isExpandable = false,
  children,
  onClick,
}: AboutHeaderMenuItemProps) => {
  const labelClassName = `text-foreground-primary-header-text relative pr-4 text-[0.9375rem] font-bold ${
    isExpandable
      ? `after:absolute after:top-[45%] after:right-[5%] after:block after:h-[5px] after:w-[8px] after:bg-[url('/chevron-down.svg')] after:bg-[length:8px_5px] after:bg-[position-y:50%] after:translate-y-px after:bg-no-repeat after:content-[""] after:transition-[transform] after:duration-100 after:ease-[cubic-bezier(.165,.84,.44,1)] ${
          isOpen ? 'after:rotate-180' : 'after:rotate-0'
        }`
      : ''
  }`;

  return (
    <li className="list-item list-none px-3 py-1">
      {isExpandable ? (
        <button
          type="button"
          className="inline-block cursor-pointer appearance-none rounded-sm bg-none p-0 text-center no-underline outline-none"
          aria-expanded={isOpen}
          aria-haspopup="true"
          onClick={onClick}
        >
          <span className={labelClassName}>{label}</span>
        </button>
      ) : href ? (
        <a href={href}>
          <span className={labelClassName}>{label}</span>
        </a>
      ) : (
        <span className={labelClassName}>{label}</span>
      )}

      {isExpandable && isOpen ? children : null}
    </li>
  );
};

export default AboutHeaderMenuItem;
