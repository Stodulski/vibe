import { describe, it, expect, vi } from 'vitest';
import { useEffect } from 'react';
import { act, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter, type RouteObject } from 'react-router-dom';
import { ES_AR } from '@/shared/i18n/es_AR';
import { ownerPage } from './routeHelpers';

function Crash(): never {
  throw new Error('boom');
}

const mounts = vi.fn();
function Counted() {
  useEffect(() => {
    mounts();
  }, []);
  return <p>other page</p>;
}

function renderRoutes(routes: RouteObject[], at: string) {
  const router = createMemoryRouter(routes, { initialEntries: [at] });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

const page = (component: React.ComponentType) => () => Promise.resolve({ default: component });

describe('routePage: each route has its own boundary and fallback', () => {
  it('shows the next page after the previous one crashed', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    const router = renderRoutes(
      [
        { path: '/a', element: ownerPage(page(Crash), <p>loading a</p>) },
        { path: '/b', element: ownerPage(page(Counted), <p>loading b</p>) },
      ],
      '/a',
    );
    await screen.findByRole('button', { name: ES_AR.layout.retry });

    await act(async () => {
      await router.navigate('/b');
    });

    expect(await screen.findByText('other page')).toBeInTheDocument();
  });

  it('shows the fallback of a page whose chunk is still loading', async () => {
    const router = renderRoutes(
      [
        { path: '/a', element: ownerPage(page(Counted), <p>loading a</p>) },
        { path: '/b', element: ownerPage(() => new Promise(() => undefined), <p>loading b</p>) },
      ],
      '/a',
    );
    await screen.findByText('other page');

    await act(async () => {
      await router.navigate('/b');
    });

    expect(screen.getByText('loading b')).toBeInTheDocument();
  });

  it('does not remount the page when only its params or search change', async () => {
    mounts.mockClear();
    const router = renderRoutes([{ path: '/a/:id', element: ownerPage(page(Counted), <p>loading a</p>) }], '/a/1');
    await screen.findByText('other page');

    await act(async () => {
      await router.navigate('/a/2?tab=x');
    });

    expect(mounts).toHaveBeenCalledTimes(1);
  });
});
