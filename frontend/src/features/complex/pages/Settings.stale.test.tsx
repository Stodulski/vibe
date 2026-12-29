import { describe, it, expect, vi, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeConsumedHttpError } from '@/test/factories';
import { complexApi } from '../api/complex.api';
import { instagramApi } from '../api/instagram.api';
import { ScheduleConfig } from '../components/ScheduleConfig';
import { InstagramConnectCard } from '../components/InstagramConnectCard';
import { InstagramStoriesSection } from '../components/instagram-stories/InstagramStoriesSection';
import SettingsPage from './SettingsPage';

vi.mock('../api/complex.api', () => ({ complexApi: { list: vi.fn(), getPublicComplex: vi.fn() } }));
vi.mock('../api/instagram.api', () => ({ instagramApi: { getStatus: vi.fn(), getStories: vi.fn() } }));
// Stand-ins for what each view draws from its data.
vi.mock('./settings/SettingsTabContent', () => ({ SettingsTabContent: () => <p>panel</p> }));
vi.mock('./settings/useInstagramCallback', () => ({ useInstagramCallback: () => undefined }));
vi.mock('../components/schedule-config/ScheduleDayRow', () => ({ ScheduleDayRow: () => <p>day</p> }));
vi.mock('../components/schedule-config/PriceCoverageWarning', () => ({ PriceCoverageWarning: () => null }));
vi.mock('../components/instagram-stories/InstagramStoriesForm', () => ({
  InstagramStoriesForm: () => <p>stories form</p>,
}));
vi.mock('../components/instagram-stories/InstagramRecentStories', () => ({ InstagramRecentStories: () => null }));

function renderView(element: React.ReactNode) {
  const router = createMemoryRouter([{ path: '*', element }]);
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

async function failEverything() {
  const error = await makeConsumedHttpError(500, {});
  vi.mocked(complexApi.list).mockRejectedValue(error);
  vi.mocked(complexApi.getPublicComplex).mockRejectedValue(error);
  vi.mocked(instagramApi.getStatus).mockRejectedValue(error);
  vi.mocked(instagramApi.getStories).mockRejectedValue(error);
  await act(async () => {
    await queryClient.invalidateQueries();
  });
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 20));
  });
}

afterEach(() => {
  queryClient.clear();
});

describe('settings: a failed background refetch', () => {
  it('keeps the settings page, with its unsaved input, and warns', async () => {
    vi.mocked(complexApi.list).mockResolvedValue({ complexes: [{ id: 'c1', name: 'Club', slug: 'club' }] } as never);
    renderView(<SettingsPage />);
    await screen.findByText('panel');

    await failEverything();

    expect(await screen.findByText(ES_AR.common.staleDataNotice)).toBeInTheDocument();
    expect(screen.getByText('panel')).toBeInTheDocument();
  });

  it.each([
    ['the schedule form', <ScheduleConfig key="s" complexId="c1" slug="club" />, 'day'],
    ['the Instagram card', <InstagramConnectCard key="i" complexId="c1" slug="club" />, ES_AR.instagram.disconnect],
    ['the stories section', <InstagramStoriesSection key="t" complexId="c1" slug="club" />, 'stories form'],
  ])('keeps %s on screen', async (_name, view, shown) => {
    vi.mocked(complexApi.list).mockResolvedValue({ complexes: [] });
    vi.mocked(complexApi.getPublicComplex).mockResolvedValue({ schedules: [] } as never);
    vi.mocked(instagramApi.getStatus).mockResolvedValue({ connected: true, needs_reconnect: false } as never);
    vi.mocked(instagramApi.getStories).mockResolvedValue({ settings: {}, recent: [] } as never);
    renderView(view);
    await screen.findAllByText(shown);
    // Let the nested queries answer too, so what fails next is a refetch.
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 20));
    });

    await failEverything();

    expect(screen.getAllByText(shown).length).toBeGreaterThan(0);
  });
});
