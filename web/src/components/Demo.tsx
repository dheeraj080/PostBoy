import React from 'react';

/**
 * Real TUI recording generated on CI from tui.tape. The interactive
 * simulation in the hero is intentionally separate: this is the actual app.
 */
export function Demo() {
  return (
    <section id="demo" className="py-16 border-b border-[#3E3E42] bg-[#181818]">
      <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex flex-wrap items-end justify-between gap-4 mb-6">
          <div>
            <p className="font-mono text-xs uppercase tracking-widest text-[#FF6C37] mb-2">
              Demo
            </p>
            <h2 className="text-2xl sm:text-3xl font-bold font-mono text-white">
              See it in action
            </h2>
          </div>
          <a
            href="https://github.com/dheeraj080/PostBoy/blob/main/tui.tape"
            target="_blank"
            rel="noopener noreferrer"
            className="font-mono text-xs text-[#9CDCFE] hover:text-white hover:underline focus:outline-none focus-visible:ring-2 focus-visible:ring-[#9CDCFE] rounded"
          >
            View the recording script →
          </a>
        </div>

        <img
          src="/tui.gif"
          alt="PostBoy sending a POST request with a JSON body and displaying a JSON response"
          className="w-full rounded-lg border border-[#3E3E42] shadow-2xl bg-[#1E1E1E]"
          loading="lazy"
          width={1120}
          height={800}
        />

        <p className="mt-3 text-center text-[11px] font-mono text-[#858585]">
          Recorded from the real TUI with VHS · regenerated on CI from tui.tape
        </p>
      </div>
    </section>
  );
}
