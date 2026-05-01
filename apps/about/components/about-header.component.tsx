'use client';

import { useState } from 'react';
import { appUrl } from '@/lib/env';

import AboutHeaderMenuItem from './about-header-menu-item.component';

const AboutHeader = () => {
  const [openMenuItem, setOpenMenuItem] = useState<string | null>(null);

  const handleMenuItemClick = (label: string) => {
    setOpenMenuItem((current) => (current === label ? null : label));
  };

  return (
    <header className="block">
      <nav
        className="bg-background absolute top-0 h-20 w-full border-b-0 p-0"
        aria-label="Primary Navigation"
        role="navigation"
      >
        <div className="mx-auto flex h-full justify-between p-0 lg:max-w-[76.875rem]">
          <nav className="align-center relative flex flex-1 list-none p-0">
            <ul className="mt-[1.125rem] mb-4 flex flex-1 p-0 text-lg leading-[1.555] font-normal tracking-[-0.0012em]">
              <AboutHeaderMenuItem
                label="Features"
                isExpandable={true}
                isOpen={openMenuItem === 'Features'}
                onClick={() => handleMenuItemClick('Features')}
              />
            </ul>
            <div className="flex items-center py-4">
              <AboutHeaderMenuItem label="Sign in" href={appUrl} />
            </div>
          </nav>
        </div>
      </nav>
    </header>
  );
};

export default AboutHeader;
