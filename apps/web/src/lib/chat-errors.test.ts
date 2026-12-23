import { describe, expect, test } from "bun:test";
import { friendlyChatError } from "./chat-errors";

describe("friendlyChatError", () => {
  test("maps missing API key to Spanish", () => {
    const r = friendlyChatError(
      503,
      "GOOGLE_GENERATIVE_AI_API_KEY is not configured",
    );
    expect(r.message).toMatch(/asistente no está configurado/i);
  });

  test("maps campus not connected", () => {
    const r = friendlyChatError(404, "Campus not connected");
    expect(r.message).toMatch(/campus conectado/i);
  });
});
