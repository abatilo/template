const checklist = [
  {
    title: 'Yarn 4 workspace',
    detail: 'Workspaces stay in sync with the root tooling used across your other repos.',
  },
  {
    title: 'Vite + React',
    detail: 'Hot reload ready; edit src/App.tsx and watch changes instantly.',
  },
  {
    title: 'Tailwind v4',
    detail: 'Utility-first styling out of the box—no extra config needed.',
  },
];

const App = () => (
  <div className="min-h-screen bg-slate-950 text-slate-50 flex items-center justify-center px-6 py-12">
    <div className="max-w-4xl w-full space-y-10">
      <header className="space-y-3 text-center">
        <p className="text-xs font-semibold tracking-[0.3em] text-cyan-200/80 uppercase">Template Starter</p>
        <h1 className="text-4xl font-bold sm:text-5xl">Ready for your next idea</h1>
        <p className="text-slate-300 max-w-2xl mx-auto">
          A minimal React + Vite skeleton that mirrors the MentallyAnimated layout—kept intentionally small so you can
          drop in real features without wrestling tooling first.
        </p>
      </header>

      <div className="grid gap-4 sm:grid-cols-3">
        {checklist.map((item) => (
          <div
            key={item.title}
            className="rounded-2xl border border-slate-800 bg-slate-900/60 p-5 shadow-lg shadow-cyan-500/5"
          >
            <h2 className="text-lg font-semibold text-cyan-100">{item.title}</h2>
            <p className="mt-2 text-sm text-slate-300 leading-relaxed">{item.detail}</p>
          </div>
        ))}
      </div>

      <div className="flex flex-col sm:flex-row items-center justify-center gap-3">
        <a
          className="rounded-full bg-cyan-400 px-5 py-2 text-slate-900 font-semibold shadow-lg shadow-cyan-500/30 transition hover:-translate-y-[1px] hover:bg-cyan-300"
          href="https://vite.dev/"
          target="_blank"
          rel="noreferrer"
        >
          Open Vite docs
        </a>
        <a
          className="rounded-full border border-slate-700 px-5 py-2 text-slate-200 font-semibold transition hover:-translate-y-[1px] hover:border-cyan-400 hover:text-cyan-100"
          href="https://tailwindcss.com/docs"
          target="_blank"
          rel="noreferrer"
        >
          Tailwind docs
        </a>
      </div>
    </div>
  </div>
);

export default App;
