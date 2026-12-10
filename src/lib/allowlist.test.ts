import { describe, expect, it } from "vitest";
import { devLoginEnabled, isAllowedEmail, parseAllowlist } from "./allowlist";

describe("allowlist", () => {
  const list = " Dad@Gmail.com, me@example.com;other@example.com ";

  it("parses commas, semicolons and spaces, ignoring case", () => {
    expect([...parseAllowlist(list)]).toEqual(["dad@gmail.com", "me@example.com", "other@example.com"]);
  });

  it("allows listed emails regardless of case", () => {
    expect(isAllowedEmail("DAD@gmail.com", list)).toBe(true);
    expect(isAllowedEmail("stranger@gmail.com", list)).toBe(false);
  });

  it("lets nobody in when the list is empty or the email is missing", () => {
    expect(isAllowedEmail("dad@gmail.com", "")).toBe(false);
    expect(isAllowedEmail("dad@gmail.com", undefined)).toBe(false);
    expect(isAllowedEmail(undefined, list)).toBe(false);
  });
});

describe("devLoginEnabled", () => {
  it("is on only when asked for outside production", () => {
    expect(devLoginEnabled({ HERMES_DEV_LOGIN: "1", NODE_ENV: "development" })).toBe(true);
    expect(devLoginEnabled({ HERMES_DEV_LOGIN: "1", NODE_ENV: "production" })).toBe(false);
    expect(devLoginEnabled({ NODE_ENV: "development" })).toBe(false);
  });
});
