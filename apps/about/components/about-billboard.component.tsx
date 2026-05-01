const AboutBillboard = () => {
  return (
    <section className="mx-auto mb-0 overflow-hidden pt-28 pb-12 text-center md:max-w-none md:pt-32 md:pb-20">
      <div className="mx-auto flex flex-col px-[8vw] md:px-[4vw] min-[84.875rem]:max-w-[76.875rem] min-[84.875rem]:p-0">
        <h1 className="text-primary mx-auto max-w-[24ch] text-center text-[clamp(3rem,8vw,5rem)] leading-[0.95] font-bold tracking-[-0.03em]">
          <span className="block">Build tight-knit communities</span>
          <span className="block">around what you love.</span>
        </h1>
        <p className="text-foreground-secondary mx-auto mt-4 max-w-[44rem] text-center text-[clamp(1.125rem,2vw,1.625rem)] leading-[1.25] font-medium tracking-[-0.01em] md:mt-5">
          BearlyAwake turns live chat into searchable, lasting community
        </p>
      </div>
    </section>
  );
};

export default AboutBillboard;
