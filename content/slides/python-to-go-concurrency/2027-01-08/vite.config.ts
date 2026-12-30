import { fileURLToPath } from 'node:url'

// Let the dev server serve shared styles/fonts (e.g. MonoLisa woff2) from slidev-shared/.
export default {
  server: {
    fs: {
      allow: [
        fileURLToPath(new URL('.', import.meta.url)),
        fileURLToPath(new URL('../../slidev-shared', import.meta.url)),
      ],
    },
  },
}
