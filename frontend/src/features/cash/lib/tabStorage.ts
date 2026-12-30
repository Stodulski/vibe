import type { z } from 'zod';
import { safeSessionStorage } from '@/shared/lib/safeStorage';

/**
 * sessionStorage that keeps working for the life of the tab when the browser
 * refuses it (disabled, full): what it would not store is held in memory, so a
 * cart is never reread as empty. `safeSessionStorage` only swallows the error.
 */
const unstored = new Map<string, string | null>();

export function readTab(key: string): string | null {
  const held = unstored.get(key);
  return held === undefined ? safeSessionStorage.get(key) : held;
}

export function writeTab(key: string, value: string): void {
  safeSessionStorage.set(key, value);
  if (safeSessionStorage.get(key) === value) unstored.delete(key);
  else unstored.set(key, value);
}

export function removeTab(key: string): void {
  safeSessionStorage.remove(key);
  if (safeSessionStorage.get(key) === null) unstored.delete(key);
  else unstored.set(key, null);
}

export function parseStored<T>(raw: string | null, schema: z.ZodType<T>): T | null {
  if (raw === null) return null;
  try {
    const result = schema.safeParse(JSON.parse(raw));
    return result.success ? result.data : null;
  } catch {
    return null;
  }
}

/** Drops what is only held in memory, as a reload does. */
export function resetTabStorage(): void {
  unstored.clear();
}
