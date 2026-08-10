import { defineConfig } from 'vite';
import solid from 'vite-plugin-solid';

const clientHost = process.env.CLIENT_HOST || '127.0.0.1';
const clientPort = Number(process.env.CLIENT_PORT) || 25002;

export default defineConfig({
  root: 'src/client',
  plugins: [solid()],
  server: {
    host: clientHost,
    port: clientPort,
  },
  build: {
    outDir: '../../dist',
    emptyOutDir: true,
  },
});
