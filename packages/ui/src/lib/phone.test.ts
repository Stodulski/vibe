import { describe, it, expect } from "vitest";
import { formatArNationalNumber } from "./phone";

// A stored phone (+54…) used to come back into every phone field as a run of
// digits, "1150502020", while the person had typed "11 5050 2020". Argentine
// area codes are 2, 3 or 4 digits and the national number is always 10, so
// the area code decides where the spaces go.
describe("formatArNationalNumber", () => {
  it.each([
    ["1150502020", "11 5050 2020"],
    ["3514567890", "351 456 7890"],
    ["2214567890", "221 456 7890"],
    ["2254123456", "2254 12 3456"],
    ["2920123456", "2920 12 3456"],
  ])("groups %s by its area code as %s", (digits, formatted) => {
    expect(formatArNationalNumber(digits)).toBe(formatted);
  });

  it("keeps the mobile 9 in front of the grouped number", () => {
    expect(formatArNationalNumber("91150502020")).toBe("9 11 5050 2020");
  });

  it("leaves anything that is not a 10-digit national number as it is", () => {
    expect(formatArNationalNumber("")).toBe("");
    expect(formatArNationalNumber("11505")).toBe("11505");
    expect(formatArNationalNumber("115050202099")).toBe("115050202099");
  });
});
