import { MapPin } from "lucide-react";
import { InstagramIcon } from "@vibe/ui";
import { BOOKING_MESSAGES } from "../../messages";
import type { PublicComplex } from "../../api/types";
import { shortAddress } from "../../lib/complexAddress";
import { instagramProfileUrl } from "../../lib/instagram";

const t = BOOKING_MESSAGES;

/** The club's Instagram profile, opened in a new tab, on the same row rhythm as the address. */
function InstagramLink({ name, handle }: { name: string; handle: string }) {
  return (
    <a
      href={instagramProfileUrl(handle)}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={`${t.publicBooking.instagramOf} ${name}: @${handle}`}
      className="hover:underline underline-offset-4 flex w-fit items-center gap-2 transition-colors pointer-coarse:-my-[15px] pointer-coarse:min-h-0 pointer-coarse:py-[15px]"
    >
      <InstagramIcon className="text-primary-400 size-3 shrink-0 sm:size-3.5" />
      <span>@{handle}</span>
    </a>
  );
}

/**
 * Where the club is and its Instagram, one per row. A detail the club has not
 * filled in is left out rather than shown empty.
 *
 * No phone, email or WhatsApp: the page is where players book, so it offers no
 * way around it (owner decision, 2026-12-02; WhatsApp left on 2026-11-08). The
 * Instagram stays as the club's showcase.
 *
 * A column, not a row: each fact is one line and they align down one edge.
 * The Instagram link keeps the 44px tap area a touch screen needs as padding
 * and takes it back as negative margin, so the rows sit on the same rhythm.
 */
export function ComplexInfoRow({ complex }: { complex: PublicComplex }) {
  return (
    <div className="text-micro text-text-secondary mt-3 flex flex-col gap-2 sm:text-xs lg:gap-2.5 lg:text-sm">
      {/* Every row centres its icon against the text, so the icons share one baseline. */}
      <div className="flex items-center gap-2">
        <MapPin
          className="text-primary-400 size-3 shrink-0 sm:size-3.5"
          aria-hidden="true"
        />
        <span>{shortAddress(complex)}</span>
      </div>

      {complex.instagram && (
        <InstagramLink name={complex.name} handle={complex.instagram} />
      )}
    </div>
  );
}
