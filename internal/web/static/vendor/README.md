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
