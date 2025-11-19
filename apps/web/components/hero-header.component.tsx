const HeroHeader = () => {
  return (
    <main className="mx-auto max-w-5xl px-6 py-24 text-center">
      <h1 className="text-4xl md:text-6xl lg:text-7xl font-semibold leading-tight tracking-tight">
        Manage your brand across your entire{' '}
        <span className="relative inline-block group">
          {/* Base white text */}
          <span>Windows</span>

          {/* Gradient shimmer overlay */}
          <span
            className="
                cursor-default
                absolute inset-0
                bg-clip-text text-transparent
                opacity-0
                transition-opacity duration-400 ease-out
                group-hover:opacity-100
                group-hover:animate-[shimmer_1.4s_linear_infinite]
              "
            style={{
              backgroundImage:
                'linear-gradient(90deg, #1d1640 0%, #3d276f 25%, #7152d8 50%, #3d276f 75%, #1d1640 100%)',
              backgroundSize: '200% 100%',
            }}
          >
            Windows
          </span>

          <sup className="absolute -top-1 -right-3 mt-2 text-xl md:text-2xl leading-none">
            ™
          </sup>
        </span>{' '}
        fleet.
      </h1>

      <p className="mt-6 text-lg md:text-2xl max-w-3xl mx-auto opacity-{85}">
        BearlyAwake enables marketing teams to manage lockscreens
      </p>
      <p className="text-lg md:text-2xl max-w-3xl mx-auto opacity-{85}">
        in an enterprise environment.
      </p>
    </main>
  );
};

export default HeroHeader;
