import { defineConfig } from 'vite'
import solid from 'vite-plugin-solid'
import { existsSync } from 'node:fs'

export default defineConfig(({ command }) => {
  if (command === 'build' && !existsSync(new URL('./public/media/gametosteam-overview.mp4', import.meta.url))) {
    throw new Error('Missing overview video. Run pnpm build:release on Windows first.')
  }
  return { base: './', plugins: [solid()] }
})
