# upkeep website

The page at https://www.benfourie.com/upkeep/. One Astro page, `src/pages/index.astro`, published by the `website` workflow when a push to `main` changes it.

```sh
npm ci
npm run dev      # serve it with hot reload
npm run check    # check types
npm run build    # build to dist
```

- Describe only what the latest release does. A feature that is on `main` but not released waits for the release.
- The screenshots are the README's, from `docs/screenshots`.
- `public/demo.mp4` is recorded with `demo/website.tape`. `public/demo.png` is a frame of it, shown before it plays: `ffmpeg -ss 9 -i public/demo.mp4 -frames:v 1 public/demo.png`.
- No em-dashes in the copy, as on the rest of benfourie.com.
