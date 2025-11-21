const HeroHeader = () => {
  return (
    <section className="w-full">
      <div className="mx-auto max-w-7xl flex flex-col items-center text-center px-8 py-28">
        <div className="max-w-4xl">
          <h1 className="text-5xl md:text-7xl lg:text-8xl font-semibold leading-tight tracking-tight">
            Manage your brand across your entire{' '}
            <span className="relative inline-flex items-baseline leading-none group">
              {/* Windows word */}
              <span className="relative inline-block">
                {/* Base white text */}
                <span className="transition-opacity duration-300 group-hover:opacity-0">
                  Windows
                </span>

                {/* Gradient shimmer overlay */}
                <span
                  className="
                    pointer-events-none
                    absolute inset-0
                    bg-clip-text text-transparent
                    opacity-0
                    transition-opacity duration-300
                    group-hover:opacity-100
                    group-hover:animate-[shimmer_2s_linear_infinite]
                    whitespace-nowrap
                  "
                  style={{
                    backgroundImage:
                      'linear-gradient(90deg, #419392 25%, #8fe3cf 50%, #419392 75%)',
                    backgroundSize: '200% 100%',
                  }}
                >
                  Windows
                </span>
              </span>

              {/* ™ above the 's' */}
              <sup className="absolute -top-1 -right-3 text-xl md:text-2xl leading-none">
                ™
              </sup>
            </span>{' '}
            fleet.
          </h1>
          <p className="mt-8 text-lg md:text-2xl leading-relaxed font-medium text-[#d9e7e0]">
            BearlyAwake enables marketing teams to manage lockscreens
            <br className="hidden sm:inline" />
            <span className="ml-1 sm:ml-0">
              in an enterprise environment at scale — without relying on IT.
            </span>
          </p>{' '}
        </div>
      </div>
    </section>
  );
};

export default HeroHeader;
