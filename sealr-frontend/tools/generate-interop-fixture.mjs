import { webcrypto } from "node:crypto";
import { writeFile } from "node:fs/promises";
import {
  createAccountIdentity, encodeBase64, encryptIdentityBundle, encryptSnapshot, signBytes, signedV2Request, wrapProjectKey
} from "../assets/js/secrets-crypto.mjs";

globalThis.crypto ??= webcrypto;
const output = process.argv[2];
if (!output) throw new Error("fixture output path is required");
const accountID = "acct_browser_interop_test";
const exportKey = new Uint8Array(64).fill(0x29);
const identity = await createAccountIdentity();
const project = "browser-interop";
const environment = "test";
const projectKey = new Uint8Array(32).fill(0x42);
const plaintext = new TextEncoder().encode("SYNTHETIC_BROWSER_INTEROP=not-a-real-secret\n");
const message = new TextEncoder().encode("sealr browser interoperability signature");
const keyEnvelope = await wrapProjectKey(projectKey, project, identity.id);
const request = await signedV2Request(identity, project, { Kind: "create", Target: identity.id,
  Role: "admin", Files: {}, KeyGrants: [{ Member: identity.id, Envelope: encodeBase64(keyEnvelope) }] });
const record = {
  accountID,
  exportKey: encodeBase64(exportKey),
  encryptedBundle: encodeBase64(await encryptIdentityBundle(exportKey, accountID, identity.bundle)),
  identity: identity.id,
  encryptionPrivate: identity.encryptionPrivate,
  project,
  environment,
  projectKey: encodeBase64(projectKey),
  plaintext: encodeBase64(plaintext),
  snapshot: encodeBase64(await encryptSnapshot(projectKey, project, environment, plaintext)),
  keyEnvelope: encodeBase64(keyEnvelope),
  signedRequest: request,
  requestPayload: "sealr/request/v2\n" + JSON.stringify({ ...request, Signature: null }),
  signatureMessage: encodeBase64(message),
  signature: encodeBase64(await signBytes(identity.signingKey, message)),
};
await writeFile(output, JSON.stringify(record), { mode: 0o600 });
