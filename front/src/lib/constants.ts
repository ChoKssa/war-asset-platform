/**
 * Constantes et config dérivée de l’environnement (pas de valeurs en dur dans le code).
 */

function getEnv(key: string): string {
  try {
    const env = (import.meta as unknown as { env?: Record<string, string> }).env;
    if (env && typeof env === 'object' && key in env) {
      return String((env as Record<string, string>)[key] ?? '').trim();
    }
  } catch {
    /* ignore */
  }
  return '';
}

/** Token considéré comme "démo" (pas d’appels API réels). Vide = pas de mode démo. */
export function getDemoToken(): string {
  return getEnv('VITE_DEMO_TOKEN');
}

export function isDemoToken(token: string | null): boolean {
  const demo = getDemoToken();
  return demo !== '' && token === demo;
}
