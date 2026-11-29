import { DEFAULT_PHONE_PREFIX } from "./constants";

export function parsePhoneWithPrefix(fullPhone: string): {
  prefix: string;
  localNumber: string;
} {
  // `fullPhone` is typed as a required `string`, but react-hook-form's
  // `Controller` can pass an actually-`undefined` `field.value` at runtime
  // before the field has been touched (its declared form type is a wider lie
  // than what `defaultValues` guarantees on first render). Keep the runtime
  // guard even though TS considers it unreachable — removing it throws.
  // eslint-disable-next-line @typescript-eslint/no-unnecessary-condition -- see comment above
  if (fullPhone?.startsWith(DEFAULT_PHONE_PREFIX)) {
    return {
      prefix: DEFAULT_PHONE_PREFIX,
      localNumber: fullPhone.slice(DEFAULT_PHONE_PREFIX.length),
    };
  }

  // Anything else — no prefix, or a stale/foreign prefix from before the
  // country selector was removed — is treated as the whole local number; the
  // app only ever sends/stores `+54` numbers now.
  // eslint-disable-next-line @typescript-eslint/no-unnecessary-condition -- see comment above
  return { prefix: DEFAULT_PHONE_PREFIX, localNumber: fullPhone ?? "" };
}

export function formatE164(prefix: string, localNumber: string): string {
  // `localNumber` is whatever the user typed in the input, which may include
  // spaces or dashes copied from the placeholder's "11 2345 6789" shape —
  // E.164 (and phoneField's regex) allows digits only, so those separators
  // must be stripped here rather than left to fail validation silently.
  return prefix + localNumber.replace(/\D/g, "");
}

/**
 * The 38 Argentine geographic area codes that are three digits long. 11 is the
 * only two-digit one and every other code is four, so this set is all it
 * takes to tell where the area code ends. Source: es.wikipedia.org,
 * "Números telefónicos en Argentina" (read 2026-11-29).
 */
const THREE_DIGIT_AREA_CODES = new Set([
  "220",
  "221",
  "223",
  "230",
  "236",
  "237",
  "249",
  "260",
  "261",
  "263",
  "264",
  "266",
  "280",
  "291",
  "294",
  "297",
  "298",
  "299",
  "336",
  "341",
  "342",
  "343",
  "345",
  "348",
  "351",
  "353",
  "358",
  "362",
  "364",
  "370",
  "376",
  "379",
  "380",
  "381",
  "383",
  "385",
  "387",
  "388",
]);

function areaCodeLength(national: string): number {
  if (national.startsWith("11")) return 2;
  return THREE_DIGIT_AREA_CODES.has(national.slice(0, 3)) ? 3 : 4;
}

/**
 * Groups an Argentine national number the way people write it: area code,
 * then the subscriber number split before its last four digits
 * ("11 5050 2020", "351 456 7890", "2254 12 3456"), with the mobile 9 kept in
 * front. Anything that is not a 10-digit national number (optionally after a
 * 9) comes back untouched, so a half-typed or foreign value is never mangled.
 * Display only: the stored value stays digits-only E.164.
 */
export function formatArNationalNumber(local: string): string {
  const digits = local.replace(/\D/g, "");
  const mobile = digits.length === 11 && digits.startsWith("9");
  const national = mobile ? digits.slice(1) : digits;
  if (national.length !== 10) return local;
  const area = areaCodeLength(national);
  const grouped = `${national.slice(0, area)} ${national.slice(area, 6)} ${national.slice(6)}`;
  return mobile ? `9 ${grouped}` : grouped;
}
