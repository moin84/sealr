import assert from "node:assert/strict";
import test from "node:test";
import { describeHistoryEvent } from "../src/features/projects/secrets/secret-history.js";

test("history labels every signed event with its target and role", () => {
  const names = new Map([["member-id", "Mina"]]);
  assert.equal(describeHistoryEvent({ Kind: "create" }, names), "Project created");
  assert.equal(describeHistoryEvent({ Kind: "snapshot", Environment: "production" }, names), "production secrets updated");
  assert.equal(describeHistoryEvent({ Kind: "grant", Target: "member-id", Role: "editor" }, names), "Access granted to Mina as editor");
  assert.equal(describeHistoryEvent({ Kind: "role", Target: "member-id", Role: "admin" }, names), "Mina role changed to admin");
  assert.equal(describeHistoryEvent({ Kind: "remove", Target: "member-id" }, names), "Mina removed; project key rotated");
});
