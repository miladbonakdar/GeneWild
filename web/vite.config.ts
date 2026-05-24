import { defineConfig, loadEnv } from 'vite';
import { fileURLToPath, URL } from 'node:url';

export default defineConfig(({ mode }) => {
  const env = { ...process.env, ...loadEnv(mode, process.cwd(), '') };
  const backendURL = env.GENEWILD_BACKEND_URL ?? backendURLFromEnv(env);
  const webHost = env.GENEWILD_WEB_HOST ?? '127.0.0.1';
  const webPort = numberFromEnv(env.GENEWILD_WEB_PORT, 5173);

  return {
    server: {
      host: webHost,
      port: webPort,
      proxy: {
        '/api': backendURL,
      },
    },
    preview: {
      host: webHost,
      port: webPort,
    },
	    build: {
	      rollupOptions: {
	        input: {
	          app: htmlEntry('index.html'),
	          worlds: htmlEntry('worlds.html'),
	        },
	      },
    },
  };
});

function htmlEntry(name: string): string {
  return fileURLToPath(new URL(name, import.meta.url));
}

function backendURLFromEnv(env: Record<string, string | undefined>): string {
  const host = env.GENEWILD_HOST ?? '127.0.0.1';
  const port = env.GENEWILD_PORT ?? env.PORT ?? '8080';
  return `http://${host}:${port}`;
}

function numberFromEnv(value: string | undefined, fallback: number): number {
  if (!value) {
    return fallback;
  }

  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : fallback;
}
