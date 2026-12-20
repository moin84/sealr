import test from "node:test";
import assert from "node:assert/strict";
import { webcrypto } from "node:crypto";
import { ed25519 } from "@noble/curves/ed25519.js";
import {
  createAccountIdentity, decryptIdentityBundle, decryptSnapshot, encryptIdentityBundle,
  encryptSnapshot, signBytes, signedV2Request, unwrapProjectKey, wrapProjectKey
} from "../assets/js/secrets-crypto.mjs";

globalThis.crypto ??= webcrypto;

test("browser identity bundle, signatures, project grants, and snapshots round trip", async () => {
  const accountID = "acct_synthetic_interop";
  const exportKey = new Uint8Array(64).fill(0x29);
  const identity = await createAccountIdentity();
  const encryptedBundle = await encryptIdentityBundle(exportKey, accountID, identity.bundle);
  const unlocked = await decryptIdentityBundle(exportKey, accountID, encryptedBundle);
  assert.equal(unlocked.id, identity.id);

  const signed = await signBytes(unlocked.signingKey, new TextEncoder().encode("synthetic signed event"));
  assert.equal(ed25519.verify(signed, new TextEncoder().encode("synthetic signed event"),
    Uint8Array.from(identity.id.split(".")[0].match(/../g), byte => Number.parseInt(byte, 16))), true);

  const projectKey = new Uint8Array(32).fill(0x42);
  const envelope = await wrapProjectKey(projectKey, "payments", identity.id);
  assert.deepEqual(await unwrapProjectKey(envelope, "payments", identity.id, identity.encryptionPrivate), projectKey);

  const plaintext = new TextEncoder().encode("SYNTHETIC_API_TOKEN=not-a-real-secret\n");
  const encrypted = await encryptSnapshot(projectKey, "payments", "production", plaintext);
  assert.equal(new TextDecoder().decode(await decryptSnapshot(projectKey, "payments", "production", encrypted)),
    new TextDecoder().decode(plaintext));
  assert.equal(new TextDecoder().decode(encrypted).includes("SYNTHETIC_API_TOKEN"), false);
  await assert.rejects(decryptSnapshot(projectKey, "another-project", "production", encrypted));
  await assert.rejects(decryptSnapshot(new Uint8Array(32).fill(0x43), "payments", "production", encrypted));
  await assert.rejects(decryptIdentityBundle(new Uint8Array(64).fill(0x93), accountID, encryptedBundle));
});

test("browser signed version 2 requests preserve omitted Go fields", async () => {
  const identity = await createAccountIdentity();
  const request = await signedV2Request(identity, "payments", { Kind: "create", Target: identity.id,
    Role: "admin", Files: {}, KeyGrants: [{ Member: identity.id, Envelope: "YWdl" }] });
  assert.equal(request.Version, 2);
  assert.equal(request.Append.Environment, undefined);
  assert.equal(request.Append.Signature.length > 20, true);
  assert.equal(request.Signature.length > 20, true);
});
