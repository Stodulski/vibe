/**
 * Behavior of /canchas, run in the browser. Two enhancements over a plain list of
 * links, both optional: the search box filters the rows and the map's pins, and the
 * map (Leaflet, the storefront's library and OpenStreetMap tiles) loads on idle so the
 * list is on screen first. Without JavaScript, or when Leaflet cannot load, the page
 * stays the list.
 */
import type { LatLngExpression, Marker } from 'leaflet';
import { foldSearch } from './fold.ts';

interface Pin {
  slug: string;
  name: string;
  href: string;
  latitude: number;
  longitude: number;
}

const FIT_PADDING: [number, number] = [32, 32];
const LONE_PIN_ZOOM = 11;
const MAX_FIT_ZOOM = 12;
const TILES = 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png';

const search = document.querySelector<HTMLElement>('[data-city-search]');
const input = document.querySelector<HTMLInputElement>('[data-city-search-input]');
const rows = [...document.querySelectorAll<HTMLElement>('[data-city-list] > li')];
const empty = document.querySelector<HTMLElement>('[data-search-empty]');
const mapBox = document.querySelector<HTMLElement>('[data-city-map]');

/** What the map shows after each search: set once Leaflet is up. */
let showPins: ((slugs: ReadonlySet<string>) => void) | null = null;

function applySearch(): void {
  const query = foldSearch(input?.value ?? '');
  const visible = new Set<string>();
  for (const row of rows) {
    const match = query === '' || (row.dataset.search ?? '').includes(query);
    row.hidden = !match;
    if (match && row.dataset.slug) visible.add(row.dataset.slug);
  }
  empty?.toggleAttribute('hidden', visible.size > 0);
  showPins?.(visible);
}

if (search && input) {
  search.hidden = false;
  input.addEventListener('input', applySearch);
}

async function startMap(box: HTMLElement): Promise<void> {
  let pins: Pin[];
  try {
    pins = JSON.parse(box.dataset.pins ?? '[]') as Pin[];
  } catch {
    return;
  }
  if (pins.length === 0) return;

  const leaflet = await import('leaflet');
  const L = leaflet.default ?? leaflet;
  await import('leaflet/dist/leaflet.css');

  box.hidden = false;
  const map = L.map(box, { scrollWheelZoom: false, worldCopyJump: false, zoomSnap: 0.5 });
  L.tileLayer(TILES, {
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
    maxZoom: 18,
  }).addTo(map);
  box.setAttribute('role', 'application');
  const canHover = window.matchMedia('(hover: hover)').matches;
  const layer = L.layerGroup().addTo(map);
  const markers = new Map<string, Marker>();

  for (const pin of pins) {
    const marker = L.marker([pin.latitude, pin.longitude], {
      title: pin.name,
      alt: `Canchas en ${pin.name}`,
      icon: L.divIcon({ className: 'city-pin', html: '<span></span>', iconSize: [44, 44], iconAnchor: [22, 22] }),
    });
    if (canHover) {
      // A mouse sees the name on hover and a click opens the city.
      marker.bindTooltip(pin.name, { direction: 'top', offset: [0, -14] });
      marker.on('click', () => window.location.assign(pin.href));
    } else {
      // A finger sees the name first, then taps the link.
      const popup = document.createElement('div');
      const name = document.createElement('strong');
      name.textContent = pin.name;
      const link = document.createElement('a');
      link.href = pin.href;
      link.textContent = 'Ver canchas';
      link.style.display = 'block';
      link.style.padding = '0.5rem 0';
      popup.append(name, link);
      marker.bindPopup(popup, { closeButton: false, offset: [0, -14] });
    }
    markers.set(pin.slug, marker);
  }

  const fit = (slugs: ReadonlySet<string>): void => {
    layer.clearLayers();
    const shown: LatLngExpression[] = [];
    for (const pin of pins) {
      const marker = markers.get(pin.slug);
      if (!marker || !slugs.has(pin.slug)) continue;
      layer.addLayer(marker);
      shown.push([pin.latitude, pin.longitude]);
    }
    if (shown.length === 0) return;
    if (shown.length === 1) map.setView(shown[0], LONE_PIN_ZOOM);
    else map.fitBounds(L.latLngBounds(shown), { padding: FIT_PADDING, maxZoom: MAX_FIT_ZOOM });
  };

  showPins = fit;
  fit(new Set(rows.flatMap((row) => (row.hidden || !row.dataset.slug ? [] : [row.dataset.slug]))));
  // The box was hidden a moment ago: let Leaflet measure it again.
  requestAnimationFrame(() => map.invalidateSize());
}

if (mapBox) {
  const box = mapBox;
  const start = (): void => {
    void startMap(box).catch((error: unknown) => {
      // The list already works; a map that cannot load just stays hidden.
      console.error('city map unavailable', error);
      box.hidden = true;
    });
  };
  const whenIdle = (): void => {
    if ('requestIdleCallback' in window) window.requestIdleCallback(start, { timeout: 2000 });
    else window.setTimeout(start, 200);
  };
  if ('IntersectionObserver' in window) {
    // Observe the page-level wrapper: the box itself is hidden, so it has no geometry.
    const target = box.parentElement ?? box;
    const observer = new IntersectionObserver(
      (entries) => {
        if (!entries.some((entry) => entry.isIntersecting)) return;
        observer.disconnect();
        whenIdle();
      },
      { rootMargin: '200px' },
    );
    observer.observe(target);
  } else {
    whenIdle();
  }
}
