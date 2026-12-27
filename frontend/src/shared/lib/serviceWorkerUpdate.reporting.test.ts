import { afterEach, describe, expect, it, vi } from 'vitest';
import type { registerSW } from 'virtual:pwa-register';
import { setupServiceWorkerUpdates } from './serviceWorkerUpdate';

const captureException = vi.hoisted(() => vi.fn<(...args: unknown[]) => void>());
vi.mock('./observability', () => ({ captureException, setUser: vi.fn() }));

type RegisterOptions = NonNullable<Parameters<typeof registerSW>[0]>;

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('setupServiceWorkerUpdates — registration failures', () => {
  // A worker that fails to register leaves the app without its update path
  // and offline shell, and the browser only says so in a console nobody reads.
  it('reports a service worker that fails to register', () => {
    vi.stubGlobal('navigator', { serviceWorker: new EventTarget() });
    let options: RegisterOptions | undefined;
    const register = ((opts?: RegisterOptions) => {
      options = opts;
      return vi.fn<(reloadPage?: boolean) => Promise<void>>().mockResolvedValue(undefined);
    }) as typeof registerSW;
    setupServiceWorkerUpdates(register);

    const error = new Error('SecurityError: The operation is insecure.');
    options?.onRegisterError?.(error);

    expect(captureException).toHaveBeenCalledWith(error, { tags: { flow: 'sw_register' } });
  });
});
