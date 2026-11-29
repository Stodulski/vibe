import { useEffect, useRef } from 'react';
import { useSearchParams } from 'react-router-dom';

/** The query parameter a link uses to land on this page with the new-booking form open. */
export const OPEN_CREATE_PARAM = 'nueva';

/**
 * Opens the new-booking form when the page is reached with `?nueva=1`, the
 * dashboard's "Cargar un turno". The calendar opens scrolled to the day's
 * hours, which puts the page's own "Nueva reserva" button out of view, so a
 * first-time owner arriving from that link landed on an empty grid with no
 * button in sight.
 *
 * The parameter is dropped once used (other parameters kept), so a reload or
 * Back does not open the form again.
 */
export function useOpenCreateFromUrl(openCreate: () => void) {
  const [searchParams, setSearchParams] = useSearchParams();
  const wanted = searchParams.get(OPEN_CREATE_PARAM) === '1';
  const done = useRef(false);

  useEffect(() => {
    if (!wanted || done.current) return;
    done.current = true;
    openCreate();
    setSearchParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        next.delete(OPEN_CREATE_PARAM);
        return next;
      },
      { replace: true },
    );
  }, [wanted, openCreate, setSearchParams]);
}
