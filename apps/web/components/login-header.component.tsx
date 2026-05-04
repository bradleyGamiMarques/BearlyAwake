'use client';

import * as m from 'motion/react-m';
import type { Variants } from 'motion/react';

const fadeVariants: Variants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { duration: 0.7, ease: 'easeOut' },
  },
};

const LoginHeader = () => {
  return (
    <m.header
      variants={fadeVariants}
      className="hidden lg:col-start-2 lg:row-start-2 lg:block lg:px-8 lg:pb-4"
    >
      <div className="max-w-md">
        <h1 className="text-4xl font-bold tracking-tight whitespace-nowrap">
          Your community is out there
        </h1>
        <p className="mt-3 text-3xl font-bold tracking-tight">
          Join them today.
        </p>
      </div>
    </m.header>
  );
};

export default LoginHeader;
