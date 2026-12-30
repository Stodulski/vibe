import { useEffect, useMemo, useSyncExternalStore } from 'react';
import { z } from 'zod';
import { COUNTER_PAYMENT_METHODS } from '@/shared/lib/paymentMethods';
import { balanceLineSchema, cartLineSchema, loadBalanceCart, loadCart, saveBalanceCart, saveCart } from './cartStorage';
import { parseStored, readTab, removeTab, resetTabStorage, writeTab } from './tabStorage';
import { removeChargedLines, type CartLine } from './cart';
import { removeChargedBalances, type BalanceLine } from './balanceCart';
import type { CreateSaleRequest } from '@/shared/types/api.types';

/**
 * What a sale needs to outlive the page that sent it, per complex:
 *
 * - the attempt: the exact request and Idempotency-Key, stored from the moment
 *   it is sent until the server confirms or definitively refuses it, so it can
 *   be retried as it was even after a reload. Once it ends unconfirmed, its
 *   lines leave the cart for the attempt, so the next customer's cart is never
 *   mixed up with them;
 * - whether it is in flight, held here rather than in the query cache, which a
 *   logout or an expired session empties while the request still runs;
 * - a revision of the stored cart, which tells a mounted cart to reread it.
 */
const attemptSchema = z.object({
  key: z.string(),
  userId: z.string(),
  sessionId: z.string().nullable(),
  createdAt: z.number(),
  // Key order is the order sent: a retry must repeat the body byte for byte.
  request: z.object({
    items: z.array(z.object({ product_id: z.string(), quantity: z.number().int().positive() })),
    booking_payments: z.array(z.object({ booking_id: z.string(), amount: z.number().int().positive() })),
    method: z.enum(COUNTER_PAYMENT_METHODS),
    note: z.string().optional(),
  }),
  /** What was sent, as cart lines: what the notice shows and a discard puts back. */
  lines: z.object({ products: z.array(cartLineSchema), balances: z.array(balanceLineSchema) }),
  /** Whether those lines already left the cart. */
  setAside: z.boolean(),
});

export interface SaleAttempt {
  key: string;
  userId: string;
  sessionId: string | null;
  createdAt: number;
  request: CreateSaleRequest;
  lines: SaleLines;
  setAside: boolean;
}

export interface SaleLines {
  products: CartLine[];
  balances: BalanceLine[];
}

/** How long the backend remembers a key (backend/internal/middleware/idempotency.go). */
const ATTEMPT_TTL_MS = 24 * 60 * 60 * 1000;

type Flight = 'charge' | 'retry';

const flights = new Map<string, Flight>();
const revisions = new Map<string, number>();
const listeners = new Set<() => void>();

function notify(): void {
  listeners.forEach((listener) => {
    listener();
  });
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** Forgets everything held in memory, as a reload does. */
export function resetSaleState(): void {
  flights.clear();
  revisions.clear();
  resetTabStorage();
  notify();
}

function attemptStorageKey(complexId: string): string {
  return `vibe_pos_attempt_${complexId}`;
}

function readRaw(complexId: string): string | null {
  return readTab(attemptStorageKey(complexId));
}

function parseAttempt(raw: string | null): SaleAttempt | null {
  return parseStored(raw, attemptSchema);
}

function isExpired(attempt: SaleAttempt): boolean {
  return Date.now() - attempt.createdAt > ATTEMPT_TTL_MS;
}

/** Whether a stored attempt still stops a new charge. An unknown user is blocked, never overwritten. */
export function hasBlockingAttempt(complexId: string, userId: string): boolean {
  const attempt = parseAttempt(readRaw(complexId));
  return attempt !== null && (!userId || (attempt.userId === userId && !isExpired(attempt)));
}

/** Whether `key` is still the kept sale and nothing is in flight: it may be retried or discarded. */
export function isKept(complexId: string, key: string): boolean {
  return !flights.has(complexId) && parseAttempt(readRaw(complexId))?.key === key;
}

export function saveAttempt(complexId: string, attempt: SaleAttempt): void {
  writeTab(attemptStorageKey(complexId), JSON.stringify(attempt));
  notify();
}

/** `key` keeps a late answer from removing a newer attempt. */
export function removeAttempt(complexId: string, key: string): void {
  if (parseAttempt(readRaw(complexId))?.key !== key) return;
  removeTab(attemptStorageKey(complexId));
  notify();
}

/** What the cart has to tell the owner after moving lines on its own. */
const noticesSchema = z.object({
  /** A kept sale outlived its key: it may or may not have been recorded. */
  expired: z.boolean().optional(),
  /** Returned lines did not all fit. */
  cartLimit: z.boolean().optional(),
  balanceDropped: z.boolean().optional(),
});

export type SaleNotice = keyof z.infer<typeof noticesSchema>;

function noticesStorageKey(complexId: string): string {
  return `vibe_pos_sale_notices_${complexId}`;
}

function setNotice(complexId: string, notice: SaleNotice, shown: boolean): void {
  const notices = parseStored(readTab(noticesStorageKey(complexId)), noticesSchema) ?? {};
  if ((notices[notice] ?? false) === shown) return;
  writeTab(noticesStorageKey(complexId), JSON.stringify({ ...notices, [notice]: shown }));
  notify();
}

export function dismissSaleNotice(complexId: string, notice: SaleNotice): void {
  setNotice(complexId, notice, false);
}

export function useSaleNotice(complexId: string, notice: SaleNotice): boolean {
  return useSyncExternalStore(
    subscribe,
    () => parseStored(readTab(noticesStorageKey(complexId)), noticesSchema)?.[notice] ?? false,
  );
}

/**
 * Past the key's life a retry would be a new sale, so this user's kept sale is
 * given up: its lines return to the cart and the owner is told to check the
 * shift's sales first. False when there is nothing to expire.
 */
export function expireAttempt(complexId: string, userId: string): boolean {
  const attempt = parseAttempt(readRaw(complexId));
  if (attempt?.userId !== userId || !isExpired(attempt) || flights.has(complexId)) return false;
  putBack(complexId, attempt);
  setNotice(complexId, 'expired', true);
  removeAttempt(complexId, attempt.key);
  return true;
}

/**
 * This user's kept attempt. An expired one is given up, another user's is
 * dropped. With no user (session expired) it is hidden but kept for the next
 * sign-in.
 */
export function useSaleAttempt(complexId: string, userId: string): SaleAttempt | null {
  const raw = useSyncExternalStore(subscribe, () => readRaw(complexId));
  const attempt = useMemo(() => parseAttempt(raw), [raw]);
  const stale = attempt !== null && (isExpired(attempt) || (userId !== '' && attempt.userId !== userId));

  useEffect(() => {
    if (stale) {
      if (userId === '') return;
      if (attempt.userId === userId) expireAttempt(complexId, userId);
      else removeAttempt(complexId, attempt.key);
    }
    // Kept with nothing in flight: a reload cut its charge short.
    else if (attempt && !attempt.setAside && !flights.has(complexId)) setAsideAttempt(complexId);
  }, [stale, complexId, userId, attempt]);

  return attempt !== null && !stale && attempt.userId === userId ? attempt : null;
}

/** False when this complex already has a sale in flight. Synchronous, so two taps send one. */
export function startFlight(complexId: string, flight: Flight): boolean {
  if (flights.has(complexId)) return false;
  flights.set(complexId, flight);
  notify();
  return true;
}

export function endFlight(complexId: string): void {
  flights.delete(complexId);
  notify();
}

export function useSaleFlight(complexId: string): Flight | null {
  return useSyncExternalStore(subscribe, () => flights.get(complexId) ?? null);
}

function cartChanged(complexId: string): void {
  revisions.set(complexId, cartRevision(complexId) + 1);
  notify();
}

function takeFromStoredCart(complexId: string, request: CreateSaleRequest): void {
  const products = request.items.map((item) => ({ productId: item.product_id, quantity: item.quantity ?? 0 }));
  const bookingIds = (request.booking_payments ?? []).map((payment) => payment.booking_id);
  saveCart(complexId, removeChargedLines(loadCart(complexId), products));
  saveBalanceCart(complexId, removeChargedBalances(loadBalanceCart(complexId), bookingIds));
}

/**
 * Moves the lines of a sale that ended unconfirmed out of the cart, once. They
 * stay in the attempt until a retry confirms it, or they are put back.
 */
export function setAsideAttempt(complexId: string): void {
  const attempt = parseAttempt(readRaw(complexId));
  if (!attempt || attempt.setAside) return;
  saveAttempt(complexId, { ...attempt, setAside: true });
  takeFromStoredCart(complexId, attempt.request);
  cartChanged(complexId);
}

const units = (lines: CartLine[]) => lines.reduce((sum, line) => sum + line.quantity, 0);

/**
 * Returns the set-aside lines to the cart. Loading merges and caps them as any
 * stored cart, so they go first: what no longer fits is from the newer cart,
 * and a notice says so.
 */
export function putBack(complexId: string, attempt: SaleAttempt): void {
  if (!attempt.setAside) return;
  const { products, balances } = attempt.lines;
  const currentProducts = loadCart(complexId);
  const currentBalances = loadBalanceCart(complexId);
  saveCart(complexId, [...products, ...currentProducts]);
  const merged = loadCart(complexId);
  saveCart(complexId, merged);
  if (units(merged) < units(products) + units(currentProducts)) setNotice(complexId, 'cartLimit', true);
  saveBalanceCart(complexId, [...balances, ...currentBalances]);
  const mergedBalances = loadBalanceCart(complexId);
  saveBalanceCart(complexId, mergedBalances);
  if (currentBalances.some((line) => !mergedBalances.some((kept) => kept.bookingId === line.bookingId))) {
    setNotice(complexId, 'balanceDropped', true);
  }
  cartChanged(complexId);
}

/** Bookings of the kept sale: the day's list no longer owing them is not news to the cashier. */
export function keptBookingIds(complexId: string): string[] {
  return parseAttempt(readRaw(complexId))?.lines.balances.map((line) => line.bookingId) ?? [];
}

/** Takes a confirmed sale off the stored cart, wherever the page that sent it is by now. */
export function settleSale(complexId: string, request: CreateSaleRequest): void {
  takeFromStoredCart(complexId, request);
  cartChanged(complexId);
}

export function cartRevision(complexId: string | null): number {
  return revisions.get(complexId ?? '') ?? 0;
}

/** Changes when the stored cart of this complex changes under the page, so it rereads it. */
export function useCartRevision(complexId: string | null): number {
  return useSyncExternalStore(subscribe, () => cartRevision(complexId));
}
