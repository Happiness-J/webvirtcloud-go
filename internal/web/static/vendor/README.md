# Vendored browser libraries

Bundled locally; the web UI never loads a runtime CDN. Full license text in the
`*.LICENSE.md` files beside each file (both MIT).

- `motion.js` — [motion](https://github.com/motiondivision/motion) v15.0.3, official
  UMD build from `dist/motion.js`, exposes the `Motion` global (used: `Motion.animate`
  for card entrance stagger and hover transitions in `premium.js`).
- `number-flow.js` — [number-flow](https://github.com/barvian/number-flow) v0.6.2,
  the ESM `dist/index.mjs` bundled to a single IIFE file (esbuild, minified,
  `--global-name=NumberFlowLib`) so it can load as a plain `<script>` without a
  module server. Exposes the `NumberFlowLib` global (used: the `number-flow` custom
  element and its `update(value)` API in `premium.js`).

Rebuild (from the npm tarballs):

```bash
npm pack number-flow motion
npx -y esbuild number-flow/dist/index.mjs --bundle --minify --format=iife --global-name=NumberFlowLib --outfile=number-flow.js
cp motion/dist/motion.js ./
```

## Fonts

Bundled under `fonts/`. The panel references them with local `@font-face` rules in `app.css` (`font-display: swap`). No runtime font CDN.

- `fonts/inter-variable.woff2`, `fonts/inter-regular.woff2` — [Inter](https://github.com/rsms/inter) v4.1, from the official `Inter-4.1.zip` release (`web/InterVariable.woff2`, `web/Inter-Regular.woff2`). SIL Open Font License 1.1 (`fonts/inter.OFL.txt`). Variable file is the full 100–900 roman face; Regular is the static fallback.
- `fonts/jetbrains-mono-regular.woff2`, `fonts/jetbrains-mono-medium.woff2` — [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) v2.304, from the official `JetBrainsMono-2.304.zip` release (`fonts/webfonts/JetBrainsMono-Regular.woff2`, `fonts/webfonts/JetBrainsMono-Medium.woff2`). SIL Open Font License 1.1 (`fonts/jetbrains-mono.OFL.txt`).
