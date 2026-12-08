# UI research: direction, React practices, and tools

Researched 2026-12-08 against what is installed: React 19.3, Inertia React 3.11, Vite 8 (Vite Plus), `@vitejs/plugin-react` 6.3, Tailwind 4.3, shadcn (radix-nova), Laravel Go v0.2.0.

## 1. Design direction: "HN density, modern finish"

People who like HN like it because it's dense and fast. "Modern" HN redesigns that swap the list for cards get criticized for losing that density. So keep the dense list and win on the things HN never did for this content type.

**Principles**
1. **The prompt is the product.** It always shows in monospace, highlighted, one click from your clipboard. Copying beats reading.
2. **Dense lists, generous detail pages.** Feeds stay HN-tight. The prompt page gets room to breathe.
3. **Instant.** Prefetch on hover, optimistic votes, no spinners for things the server will confirm.
4. **Keyboard-first for power users**, but invisible to everyone else.
5. **Dark mode from day one.** The shadcn theme already defines `.dark` variables.

## 2. Ambitious UI ideas, ranked by value per effort

| # | Idea | Why it matters | Effort | Needs |
|---|---|---|---|---|
| 1 | **Copy from the feed.** A copy icon on every row copies the prompt without opening it. | The core action in one click. No other prompt site does this well. | S | A copy endpoint or the body in a lazy prop |
| 2 | **Optimistic up/down votes** with a small number animation | Feels instant like Reddit/HN. Inertia v3 has this built in. | S | Login, the vote action |
| 3 | **Prefetch on hover** for prompt links | Pages open instantly. One prop on `<Link>`. | XS | none |
| 4 | **Dark mode** with a toggle, stored in a cookie | Expected by the audience. Without a flash of the wrong theme if the server sets the class. | S | `inertia.ViewData` for the `<html>` class |
| 5 | **Toasts** for "Copied", "Voted", errors | Feedback without moving the layout | XS | shadcn Toast |
| 6 | **Highlighted `{{variables}}` + "fill and copy"**: detect `{{name}}` in the prompt and show small inputs. Copy produces the filled prompt. | The big differentiator. It turns a prompt into a tool. | M | Frontend only |
| 7 | **"Open in Claude / ChatGPT"** buttons that prefill the prompt | One step from browsing to using. Claude's `?q=` link prefills for review (officially documented, about a 14k character limit). ChatGPT's `?q=` is community-documented and less reliable. | S | Test both links in a real browser first |
| 8 | **⌘K command palette**: search prompts, jump to top/new/tags | Feels pro and doubles as search. | M | shadcn Command, a search endpoint |
| 9 | **Keyboard shortcuts**: `j`/`k` move, `c` copy, `a`/`z` vote, `?` help | Power-user loyalty, like HN extensions | S | shadcn Kbd for hints |
| 10 | **Infinite scroll on /new**, numbered pages on Top | New is a stream, Top is a ranking | S | `inertia.Scroll` + cursor pagination (Laravel Go docs) |
| 11 | **Leaderboard page** with a top-3 podium and a Today/Week/Month toggle | Gives the competition a stage | M | Your leaderboard design |
| 12 | **Rendered markdown** for description, example output and comments, with code highlighting | Example outputs are often code | S | react-markdown + Shiki, no raw HTML |
| 13 | **Skeletons and empty states** | Polish for deferred props and new users | XS | shadcn Skeleton, Empty |
| 14 | **Dynamic social images** per prompt (title, score, author) | Shared links look good on X and Slack, so the site grows | M | Server-side image rendering, later |

Suggested phases:
- **Phase 1, polish now, no login needed:** 3, 4, 5, 13, row copy (1), plus the tooling in section 4.
- **Phase 2, with login and votes:** 2, 9, 10.
- **Phase 3, differentiators:** 6, 7, 8, 12, then 11 once the leaderboard is designed, and 14 later.

## 3. React practices for this stack

**Let Inertia be the data layer.** Server props are the state. Don't add TanStack Query, Redux or Zustand for server data.
- Mutations go through `<Form>` / `useForm` (validation errors come back automatically) or `router.post`.
- **Optimistic updates** are built into v3: `router.optimistic((props) => ({...})).post(url)`, and also on `useForm`, `<Form optimistic>` and `useHttp`. The callback returns a partial props object that is shallow-merged. It rolls back on failure, and a 422 keeps the validation errors.
- `useHttp` handles JSON calls that shouldn't navigate, such as copy counts or autocomplete.
- `<Link prefetch>` prefetches on hover after 75 ms. Use `prefetch="mount"` for very likely next pages.
- Use `<InfiniteScroll>` with `inertia.Scroll` on the Go side. Laravel Go's docs recommend cursor pagination for feeds.
- Deferred props (`inertia.Defer`) are for slow extras. Always render a skeleton for the `undefined` first state.

**The React Compiler instead of hand-written memoization.** It automatically memoizes components. With plugin-react v6 there are two ways to turn it on:
- Stable: Babel through `@rolldown/plugin-babel` with `reactCompilerPreset()`. The README's config order is `plugins: [react(), babel({ presets: [reactCompilerPreset()] })]`.
- Experimental: native `react({ compiler: true })` with `oxc-transform-react`, which is a Rust port.
- Recommendation: use the **Babel route** now and switch to native once it's no longer experimental. Don't add `useMemo` or `useCallback` by hand unless the profiler shows a need.

**Persistent layout.** Set `Page.layout = (page) => <AppLayout>{page}</AppLayout>` so the header doesn't remount on every visit, which also keeps state like the theme or an open search box. Check the Inertia v3 persistent layouts doc for the exact React form.

**One source of truth for types.** We now hand-copy Go structs into `resources/js/types`, and they will drift. Generate them with **tygo**, which turns Go structs into TS interfaces and Go const groups into unions, then check in CI that the generated file is up to date.

**Component rules**
- Add shadcn components with the CLI instead of hand-rolling them. Treat the generated `components/ui/*` as our code: edit it freely.
- Keep pages thin: data in, layout out. Logic goes in `lib/` and small components.
- Accessibility comes from Radix through shadcn. Keep `aria-live` on copy feedback and real `<button>`/`<Link>` elements, never clickable `<div>`s.
- Keep server and client renders identical if we turn on SSR later. Our `timeAgo` reads the clock, so render it after mount or pass "now" from the server.

## 4. Tools, so we don't reinvent the wheel

| Need | Use | Notes |
|---|---|---|
| UI components | **shadcn official** | Use Command, Kbd, Toast, Tooltip, Skeleton, Empty, Toggle Group, Tabs, Dropdown Menu, Sheet (mobile nav), Avatar and Code Block before any third-party registry. |
| More components | shadcn **registry directory** (`npx shadcn add @registry/name`) | Hundreds of community registries, many marked "degraded" or "unavailable". Review the code before adding anything, as the shadcn docs warn. Possible picks: animated icons, Aceternity for marketing pages only. |
| Animation | **motion** (`motion/react`) | Only for vote counts, toasts and the podium. Keep it subtle. |
| Code highlighting | **Shiki** through shadcn Code Block or `react-shiki` | Add a custom grammar or a decoration step for `{{variables}}`. |
| Markdown | **react-markdown** + react-shiki | Lighter than Streamdown, which targets streaming AI output and costs more main-thread time. Don't enable raw HTML. |
| Go to TS types | **tygo** | `tygo.yaml` lists the packages, then run `tygo generate`. |
| Icons | lucide-react | Already installed. |
| Dates | `Intl.RelativeTimeFormat` | Already in use. No date library needed. |
| Component tests | **Vitest Browser Mode** (stable in Vitest 4) | For the copy button, variable filler and keyboard shortcuts. Runs in a real browser. |
| End-to-end | **Playwright** | A few smoke flows in CI: browse, open, copy, then sign up, post and vote once auth exists. |
| Backend page tests | Laravel Go `AssertInertia` / `AssertProp` | Already in use for props and titles. |

## 5. Not recommended (for now)

- A client data-fetching library (TanStack Query, SWR): it duplicates what Inertia does.
- A global state library: there's nothing global yet beyond the theme.
- Card-grid feeds: they lose density and are the most-criticized HN redesign pattern.
- Streamdown: it's built for streaming LLM output, which we don't have.
- Unreviewed registry components in core UI.

## Sources

- Laravel Go v0.2.0 bundled docs: `inertia.md` (prefetching, persistent layouts pointer, `ViewData`), `pagination.md` (infinite scroll, cursor pagination), `head.md`
- `node_modules/@vitejs/plugin-react/README.md` v6.3.0 (native and Babel React Compiler)
- [Inertia optimistic updates](https://laravel.com/inertia/docs/optimistic-updates), [Inertia HTTP requests (useHttp)](https://laravel.com/inertia/docs/http-requests), [Inertia forms](https://laravel.com/inertia/docs/forms), [Inertia v3 beta announcement](https://laravel.com/blog/inertiajs-v3-is-now-in-beta)
- [shadcn components](https://ui.shadcn.com/docs/components), [shadcn registry directory](https://ui.shadcn.com/docs/directory)
- [React Compiler + Vite 8 install notes](https://dev.to/recca0120/react-compiler-10-vite-8-the-right-way-to-install-after-vitejsplugin-react-v6-drops-babel-p0i), [Oxc React Compiler support](https://oxc.rs/blog/2026-08-18-react-compiler-support)
- [Vitest browser component testing](https://main.vitest.dev/guide/browser/component-testing), [Vitest Browser Mode vs Playwright](https://www.epicweb.dev/vitest-browser-mode-vs-playwright)
- [react-markdown alternatives benchmark](https://blog.logrocket.com/react-markdown-alternatives-benchmarking-3-streaming-renderers/), [react-shiki](https://npmjs.com/react-shiki)
- [tygo](https://github.com/gzuidhof/tygo)
- [Open Claude with a link](https://support.claude.com/en/articles/14729294-open-claude-desktop-with-a-link), [ChatGPT URL prefill discussion](https://community.openai.com/t/url-param-to-open-chatgpt-with-initial-message/64188)
- [HN UI density discussion](https://hn.svelte.dev/item/36180051), [prompts.chat](https://github.com/f/prompts.chat)

## Phase 1: what was built, and where it differs from the plan

Done: dark mode, toasts, prefetch on hover, copy from the feed, empty state and error page, React Compiler, persistent default layout, generated types.

- **Dark mode uses `next-themes`** (pulled in by shadcn's `sonner`) plus a small inline script in `resources/views/app.html`, not `inertia.ViewData`. The server can't see the "system" preference, and the script sets the class before first paint, so there's no flash either way.
- **Toasts use shadcn `sonner`.** shadcn's `toast` component is only for Base UI projects. Ours uses Radix.
- **Copy from the feed** calls `GET /api/prompts/{id}/body` with plain `fetch`, not `useHttp`. The clipboard write has to start during the click for Safari, so the text is handed over as a promise (`ClipboardItem`). See `lib/clipboard.ts`.
- **Skeleton was skipped**: there are no deferred props yet. Add it when one appears.
- **React Compiler** runs through `@rolldown/plugin-babel` + `reactCompilerPreset()`. The build output contains the compiler's cache markers.
- **Default layout**: `createInertiaApp({ layout: () => AppLayout })` in `app.tsx`. Pages no longer wrap themselves.
- **Types**: `tygo.yaml` lists the Go packages whose structs are props. `go tool tygo generate` writes `resources/js/types/generated/`, and CI fails if that output is stale.
