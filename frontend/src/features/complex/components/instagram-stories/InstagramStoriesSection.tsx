import { AlertTriangle, ExternalLink } from 'lucide-react';
import { Link } from 'react-router-dom';
import { Button } from '@/shared/components/ui/button';
import { ES_AR } from '@/shared/i18n/es_AR';
import { instagramDailyStoryUrl } from '@/shared/lib/publicPaths';
import { useInstagramStories } from '../../hooks/useInstagramStories';
import { useSelectedComplex } from '../../hooks/useSelectedComplex';
import { InstagramRecentStories } from './InstagramRecentStories';
import { InstagramStoriesForm } from './InstagramStoriesForm';
import { InstagramStoriesSectionSkeleton } from './InstagramStoriesSectionSkeleton';
import { InstagramStoriesShell } from './InstagramStoriesShell';

const t = ES_AR;

function PreviewLink({ slug }: { slug: string }) {
  return (
    <Button asChild variant="outline" size="sm" className="w-full sm:w-auto">
      <a href={instagramDailyStoryUrl(slug)} target="_blank" rel="noopener noreferrer">
        <ExternalLink className="size-3.5" />
        {t.instagram.stories.preview}
      </a>
    </Button>
  );
}

/** The server skips every story of a complex that takes no online bookings. */
function PaymentsNotice() {
  // Only a loaded complex can say it is not connected: nothing while loading or failed.
  const { complex } = useSelectedComplex();
  if (complex?.payments_enabled !== false) return null;

  return (
    <div
      role="note"
      className="border-warning-border bg-warning-bg text-warning-text flex items-start gap-2 rounded-xl border px-3.5 py-2.5 text-sm"
    >
      <AlertTriangle className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <div className="min-w-0 space-y-2">
        <p>{t.instagram.stories.paymentsNotice}</p>
        <Link to="/settings?tab=billing" className="inline-block font-medium underline underline-offset-2">
          {t.instagram.stories.paymentsNoticeAction}
        </Link>
      </div>
    </div>
  );
}

/**
 * Automatic stories: which types Vibe publishes and when, plus the last ones.
 * Mounted only under a usable connection; every type starts off.
 */
export function InstagramStoriesSection({ complexId, slug }: { complexId: string; slug: string }) {
  const { data, isLoading, isError, refetch } = useInstagramStories(complexId);

  if (isLoading) return <InstagramStoriesSectionSkeleton />;
  if (isError || !data) {
    return (
      <InstagramStoriesShell>
        <div className="flex flex-col items-start gap-3">
          <p className="text-text-tertiary text-sm">{t.instagram.stories.loadError}</p>
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              void refetch();
            }}
          >
            {t.common.refresh}
          </Button>
        </div>
      </InstagramStoriesShell>
    );
  }

  return (
    <InstagramStoriesShell>
      <PaymentsNotice />
      <InstagramStoriesForm complexId={complexId} settings={data.settings} preview={<PreviewLink slug={slug} />} />
      <InstagramRecentStories stories={data.recent} />
    </InstagramStoriesShell>
  );
}
