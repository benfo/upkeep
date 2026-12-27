import { defineConfig } from 'astro/config'

export default defineConfig({
  site: 'https://www.benfourie.com',
  base: '/upkeep/',
  trailingSlash: 'always',
  // The page uses the README's screenshots, which live outside this folder.
  vite: { server: { fs: { allow: ['..'] } } },
})
