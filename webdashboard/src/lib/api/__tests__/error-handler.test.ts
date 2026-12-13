import { describe, expect, it } from "vitest";

import { parseApiError } from "../error-handler";
import { ApiError } from "../errors";

describe("parseApiError", () => {
  it.each([
    [401, "errors.unauthorized", "warning"],
    [404, "errors.not_found", "warning"],
    [400, "errors.validation", "warning"],
    [422, "errors.validation", "warning"],
    [403, "errors.forbidden", "warning"],
    [500, "errors.server", "error"],
    [503, "errors.server", "error"],
    [409, "", "error"],
  ] as const)("maps status %i with a message", (status, messageKey, severity) => {
    const error = new ApiError(status, "Failure", undefined, { message: "detail" });
    expect(parseApiError(error)).toEqual({ messageKey, severity, original: error });
  });

  it.each([undefined, ""])("falls back for a missing or empty message", (message) => {
    const error = new ApiError(409, "Failure", undefined, { message });
    expect(parseApiError(error)).toEqual({ messageKey: "errors.server", severity: "error", original: error });
  });

  it.each([
    [new TypeError("Failed to fetch"), "errors.network"],
    [new TypeError("other"), "errors.unknown"],
    ["failure", ""],
    [null, "errors.unknown"],
  ])("maps non-API error %#", (error, messageKey) => {
    expect(parseApiError(error)).toEqual({ messageKey, severity: "error", original: error });
  });
});
