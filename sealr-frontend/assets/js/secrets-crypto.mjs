import * as age from "age-encryption";
import { ed25519 } from "@noble/curves/ed25519.js";

const encoder = new TextEncoder();
const decoder = new TextDecoder("utf-8", { fatal: true });
const identityPrefix = encoder.encode("sealr/account-identity/v1\n");
const encryptedBundlePrefix = encoder.encode("sealr/identity-bundle/v1\n");
const snapshotPrefix = encoder.encode("sealr/snapshot/v2\n");
const accountKeyInfo = encoder.encode("sealr/identity-bundle-key/v1");
const accountSaltDomain = "sealr/identity-bundle-salt/v1\n";
const accountAADDomain = "sealr/identity-bundle-aad/v1\n";
const maxSnapshot = 128 * 1024;

function concat(...parts) {
  const size = parts.reduce((total, part) => total + part.length, 0);
  const result = new Uint8Array(size);
  let offset = 0;
  for (const part of parts) {
    result.set(part, offset);
    offset += part.length;
  }
  return result;
}

function equalPrefix(data, prefix) {
  return data.length >= prefix.length && prefix.every((value, index) => data[index] === value);
}

function toBase64(bytes) {
  let binary = "";
  for (let i = 0; i < bytes.length; i += 0x8000) {
    binary += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  }
  return btoa(binary);
}

function fromBase64(value) {
  value = value.replace(/-/g, "+").replace(/_/g, "/");
  value = value.padEnd(Math.ceil(value.length / 4) * 4, "=");
  const binary = atob(value);
  return Uint8Array.from(binary, character => character.charCodeAt(0));
}

function hex(bytes) {
  return Array.from(bytes, value => value.toString(16).padStart(2, "0")).join("");
}

async function deriveBundleKey(exportKey, accountID) {
  if (!(exportKey instanceof Uint8Array) || exportKey.length < 32 || !accountID || accountID.length > 128) {
    throw new Error("Invalid account identity key input");
  }
  const salt = new Uint8Array(await crypto.subtle.digest("SHA-256", encoder.encode(accountSaltDomain + accountID)));
  const source = await crypto.subtle.importKey("raw", exportKey, "HKDF", false, ["deriveKey"]);
  return crypto.subtle.deriveKey({ name: "HKDF", hash: "SHA-256", salt, info: accountKeyInfo }, source,
    { name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]);
}

export async function createAccountIdentity() {
  const seed = ed25519.utils.randomSecretKey();
  const signingPublic = ed25519.getPublicKey(seed);

  const encryptionPrivate = await age.generateX25519Identity();
  const encryptionPublic = await age.identityToRecipient(encryptionPrivate);
  const privateText = encoder.encode(encryptionPrivate);
  if (privateText.length < 1 || privateText.length > 128) throw new Error("Invalid encryption identity");
  const size = new Uint8Array(2);
  new DataView(size.buffer).setUint16(0, privateText.length, false);
  const bundle = concat(identityPrefix, seed, size, privateText);
  return { id: `${hex(signingPublic)}.${encryptionPublic}`, bundle, signingKey: seed, encryptionPrivate };
}

export async function encryptIdentityBundle(exportKey, accountID, bundle) {
  const key = await deriveBundleKey(exportKey, accountID);
  const nonce = crypto.getRandomValues(new Uint8Array(12));
  const aad = encoder.encode(accountAADDomain + accountID);
  const encrypted = new Uint8Array(await crypto.subtle.encrypt({ name: "AES-GCM", iv: nonce, additionalData: aad, tagLength: 128 }, key, bundle));
  return concat(encryptedBundlePrefix, nonce, encrypted);
}

export async function decryptIdentityBundle(exportKey, accountID, encrypted) {
  const minimum = encryptedBundlePrefix.length + 12 + 16;
  if (encrypted.length < minimum || encrypted.length > minimum + 1024 || !equalPrefix(encrypted, encryptedBundlePrefix)) {
    throw new Error("Invalid encrypted identity bundle");
  }
  const key = await deriveBundleKey(exportKey, accountID);
  const nonceStart = encryptedBundlePrefix.length;
  const nonce = encrypted.slice(nonceStart, nonceStart + 12);
  const aad = encoder.encode(accountAADDomain + accountID);
  const bundle = new Uint8Array(await crypto.subtle.decrypt({ name: "AES-GCM", iv: nonce, additionalData: aad, tagLength: 128 },
    key, encrypted.slice(nonceStart + 12)));
  const minimumBundle = identityPrefix.length + 32 + 2 + 1;
  if (bundle.length < minimumBundle || bundle.length > minimumBundle + 127 || !equalPrefix(bundle, identityPrefix)) {
    throw new Error("Invalid identity bundle");
  }
  const length = new DataView(bundle.buffer, bundle.byteOffset + identityPrefix.length + 32, 2).getUint16(0, false);
  const identityStart = identityPrefix.length + 34;
  if (length < 1 || length > 128 || identityStart + length !== bundle.length) throw new Error("Invalid identity bundle");
  const seed = bundle.slice(identityPrefix.length, identityPrefix.length + 32);
  const privateText = decoder.decode(bundle.slice(identityStart));
  return { id: `${hex(ed25519.getPublicKey(seed))}.${await age.identityToRecipient(privateText)}`, bundle,
    signingKey: seed, encryptionPrivate: privateText };
}

export async function encryptSnapshot(projectKey, project, environment, plaintext) {
  if (projectKey.length !== 32 || plaintext.length > maxSnapshot || !/^[a-z][a-z0-9-]{0,31}$/.test(environment)) {
    throw new Error("Invalid snapshot input");
  }
  const aad = encoder.encode(`sealr/snapshot-aad/v2\n${project}\n${environment}`);
  const key = await crypto.subtle.importKey("raw", projectKey, "AES-GCM", false, ["encrypt"]);
  const nonce = crypto.getRandomValues(new Uint8Array(12));
  const ciphertext = new Uint8Array(await crypto.subtle.encrypt({ name: "AES-GCM", iv: nonce, additionalData: aad, tagLength: 128 }, key, plaintext));
  return concat(snapshotPrefix, nonce, ciphertext);
}

export async function decryptSnapshot(projectKey, project, environment, encrypted) {
  const minimum = snapshotPrefix.length + 12 + 16;
  if (projectKey.length !== 32 || encrypted.length < minimum || encrypted.length > maxSnapshot + minimum || !equalPrefix(encrypted, snapshotPrefix)) {
    throw new Error("Invalid encrypted snapshot");
  }
  const aad = encoder.encode(`sealr/snapshot-aad/v2\n${project}\n${environment}`);
  const key = await crypto.subtle.importKey("raw", projectKey, "AES-GCM", false, ["decrypt"]);
  const start = snapshotPrefix.length;
  return new Uint8Array(await crypto.subtle.decrypt({ name: "AES-GCM", iv: encrypted.slice(start, start + 12), additionalData: aad, tagLength: 128 },
    key, encrypted.slice(start + 12)));
}

export async function wrapProjectKey(projectKey, project, memberID) {
  const recipient = memberID.slice(memberID.indexOf(".") + 1);
  const payload = concat(encoder.encode(`sealr/project-key/v2\n${project}\n${memberID}\n`), projectKey);
  const encrypter = new age.Encrypter();
  encrypter.addRecipient(recipient);
  return encrypter.encrypt(payload);
}

export async function unwrapProjectKey(envelope, project, memberID, identity) {
  const decrypter = new age.Decrypter();
  decrypter.addIdentity(identity);
  const payload = new Uint8Array(await decrypter.decrypt(envelope));
  const prefix = encoder.encode(`sealr/project-key/v2\n${project}\n${memberID}\n`);
  if (payload.length !== prefix.length + 32 || !equalPrefix(payload, prefix)) throw new Error("Invalid project key envelope");
  return payload.slice(prefix.length);
}

export async function signBytes(key, value) {
  return ed25519.sign(value, key);
}

function goJSON(value) { return JSON.stringify(value); }

export async function signedV2Request(identity, project, fields = {}) {
  const now = Math.floor(Date.now() / 1000);
  const event = fields ? {
    Project: project, Parent: fields.Parent || "", Author: identity.id,
    Target: fields.Target || "", Role: fields.Role || "", Files: fields.Files ?? {},
    Signature: null, Version: 2, Time: fields.Time || now,
    Kind: fields.Kind || "",
    ...(fields.Environment ? { Environment: fields.Environment } : {}),
    ...(fields.KeyGrants?.length ? { KeyGrants: fields.KeyGrants } : {}),
  } : null;
  let append = event;
  if (event) {
    event.Signature = encodeBase64(await signBytes(identity.signingKey,
      encoder.encode("sealr/event/v2\n" + goJSON(event))));
  }
  const nonceBytes = crypto.getRandomValues(new Uint8Array(16));
  const nonce = Array.from(nonceBytes, value => value.toString(16).padStart(2, "0")).join("");
  const request = { Actor: identity.id, Project: project, Nonce: nonce, Time: now,
    Append: append, Signature: null, Version: 2 };
  request.Signature = encodeBase64(await signBytes(identity.signingKey,
    encoder.encode("sealr/request/v2\n" + goJSON(request))));
  return request;
}

export async function eventID(event) {
  return Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256", encoder.encode(goJSON(event)))),
    value => value.toString(16).padStart(2, "0")).join("");
}

export function encodeBase64(value) { return toBase64(value); }
export function decodeBase64(value) { return fromBase64(value); }
export { decoder as utf8Decoder, encoder as utf8Encoder };
