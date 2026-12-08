import assert from "node:assert/strict";
import test from "node:test";
import { readAsk } from "./ask.ts";

test("keeps a cited line", () => {
  const result = readAsk({ reply: "The shop kiln tops out at cone 6.", source: "kiln.txt", refused: false });
  assert.equal(result.refused, false);
  assert.equal(result.source, "kiln.txt");
});

test("empty payload refuses", () => {
  assert.equal(readAsk(null).refused, true);
});
