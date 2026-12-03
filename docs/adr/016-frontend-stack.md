# ADR-016: Frontend stack

- **Status:** Accepted
- **Date:** 2026-10-02
- **Deciders:** @Tony5897

## Context

The SPA needs type-safe URL state (filters, dates, selection), server-state caching driven by realtime invalidation, accessible primitives, an accessible drag-and-drop dispatch board, and fast tooling.

## Decision

**In use today:** React 19 with React Compiler · Vite 8 · TypeScript (strict) · **TanStack Router** (file-based, Zod-validated search params) · **TanStack Query** (all server state) · Zod · **Tailwind CSS v4** with OKLCH design tokens · **shadcn/ui** (Radix primitives, owned code) · sonner · **Biome** (lint + format) · Vitest browser mode · Storybook · Playwright + axe. pnpm workspaces; the generated client lives in `packages/api-client`.

**Planned, added when the feature that needs it lands:** TanStack Table + Virtual (large lists), React Hook Form (complex forms), dnd-kit with a keyboard alternative (dispatch board, G3), Recharts (reports), Temporal API (polyfilled where not native) for scheduling. The ⌘K page jumper is built on the Radix dialog rather than cmdk.

## Alternatives considered

| Option | Why not chosen |
|---|---|
| Next.js / RSC | SSR is not needed for an authenticated console; the BFF already exists in Go |
| React Router | Weaker typed search-param story |
| Material UI / Chakra | Harder to build a distinctive, token-driven design; heavier runtime |
| ESLint + Prettier | Two slower tools where one suffices |

## Consequences

- **Positive:** URL-as-state, typed end to end, owned component code.
- **Negative:** more libraries to keep current (weekly dependency report, ADR-022).

## Revisit if

React Compiler or TanStack Router causes blocking defects without a workaround.
