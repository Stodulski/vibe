import { ExternalLink, Unplug, Loader2 } from 'lucide-react';
import { Button } from '@/shared/components/ui/button';
import { SectionFooter } from '@/shared/components/common/SectionFooter';
import { ES_AR } from '@/shared/i18n/es_AR';
import { useLeavingPage } from '@/shared/hooks/useLeavingPage';

const t = ES_AR;

function ConnectLink({
  label,
  authUrl,
  onConnectClick,
}: {
  label: string;
  authUrl: string | null;
  onConnectClick: () => void;
}) {
  const { leaving, onLeaveClick } = useLeavingPage();
  if (!authUrl) {
    return (
      // The auth URL builds asynchronously (PKCE challenge, and now the
      // app id from GET mp/status) — rendering nothing here for that window
      // dropped the button from the layout and put it back once the URL
      // was ready, which read as the page jumping. A disabled button with
      // the same label holds the spot.
      <Button variant="outline" className="w-full sm:w-auto" disabled>
        <Loader2 className="size-3.5 animate-spin" />
        {label}
      </Button>
    );
  }
  return (
    // Secondary, not primary. This block now shares a screen with the
    // deposit form's "Guardar", and two solid brand-filled buttons on one
    // screen compete instead of ranking. "Guardar" is the recurring action
    // and keeps the fill; connecting is one-time setup, and the block
    // already announces itself with a status row and a green badge.
    <Button asChild variant="outline" className="w-full sm:w-auto">
      {/* Every way of opening the link must persist the attempt first: a
          middle-click fires `auxclick` and the context menu's "open in new
          tab" fires `contextmenu`, neither of which is a `click`. */}
      <a
        href={authUrl}
        aria-busy={leaving}
        onClick={(event) => {
          onConnectClick();
          onLeaveClick(event);
        }}
        onAuxClick={onConnectClick}
        onContextMenu={onConnectClick}
      >
        {leaving ? <Loader2 className="size-3.5 animate-spin" /> : <ExternalLink className="size-3.5" />}
        {label}
      </a>
    </Button>
  );
}

export function ConnectAction({
  connected,
  reconnectRequired,
  authUrl,
  onConnectClick,
  onDisconnectClick,
}: {
  connected: boolean;
  reconnectRequired: boolean;
  authUrl: string | null;
  onConnectClick: () => void;
  onDisconnectClick: () => void;
}) {
  const offersConnect = !connected || reconnectRequired;

  return (
    // Left, like the save above it — two actions on one screen sitting at
    // opposite edges makes the reader look for a rule that is not there.
    //
    // And no rule of its own: the section already opens with one, so a second
    // line four elements later marks a boundary that was already marked.
    <SectionFooter align="start" className="border-t-0 pt-2">
      {offersConnect && (
        <ConnectLink
          label={reconnectRequired ? t.mp.reconnect : t.mp.connect}
          authUrl={authUrl}
          onConnectClick={onConnectClick}
        />
      )}
      {/* A connection that needs renewing is still one the owner can drop. */}
      {(connected || reconnectRequired) && (
        <Button
          variant="outline"
          size="sm"
          className="border-error-border/30 text-error-text hover:bg-error-bg w-full sm:w-auto"
          onClick={onDisconnectClick}
        >
          <Unplug className="size-3.5" />
          {t.mp.disconnect}
        </Button>
      )}
    </SectionFooter>
  );
}
