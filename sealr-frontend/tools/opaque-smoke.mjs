import assert from "node:assert/strict";
import * as opaque from "@serenity-kit/opaque";
import {
  createAccountIdentity, decodeBase64, encodeBase64, encryptIdentityBundle, decryptIdentityBundle,
  encryptSnapshot, decryptSnapshot, eventID, signedV2Request, wrapProjectKey, utf8Decoder, utf8Encoder
} from "../src/shared/crypto.js";

await opaque.ready;
const [origin, emailArg, masterKey, accountName] = process.argv.slice(2);
if (!origin || !emailArg || !masterKey || !accountName) {
  throw new Error("usage: opaque-smoke.mjs ORIGIN EMAIL MASTER_KEY NAME");
}
const email = emailArg.trim().toLowerCase();
const password = "synthetic-opaque-browser-password";
const clientIdentity = { client: email, server: "sealr" };
const cookies = new Map();
const requestBodies = [];

function cookieHeader() { return Array.from(cookies, ([name, value]) => `${name}=${value}`).join("; "); }
function saveCookies(response) {
  for (const header of response.headers.getSetCookie()) {
    const pair = header.split(";", 1)[0];
    const splitAt = pair.indexOf("=");
    if (splitAt < 1) continue;
    const name = pair.slice(0, splitAt);
    const value = pair.slice(splitAt + 1);
    if (!value || /Max-Age=0/i.test(header) || /Expires=Thu, 01 Jan 1970/i.test(header)) cookies.delete(name);
    else cookies.set(name, value);
  }
}
async function post(path, body, csrf, expectedStatus = 200) {
  const encoded = JSON.stringify(body);
  requestBodies.push(encoded);
  const response = await fetch(new URL(path, origin), {
    method: "POST", cache: "no-store", credentials: "omit",
    headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf, Cookie: cookieHeader() },
    body: encoded,
  });
  saveCookies(response);
  const result = await response.json();
  assert.equal(response.status, expectedStatus, result.error || `HTTP ${response.status}`);
  return result;
}

async function get(path) {
  const response = await fetch(new URL(path, origin), { headers: { Cookie: cookieHeader() }, cache: "no-store" });
  saveCookies(response);
  return response;
}

const landing = await fetch(new URL("/", origin), { cache: "no-store" });
saveCookies(landing);
const html = await landing.text();
const csrf = html.match(/name="csrf_token" value="([^"]+)"/)?.[1];
assert.ok(csrf, "landing page supplies a CSRF token");
assert.match(html, /Create the super admin/);

const identity = await createAccountIdentity();
const registrationStart = opaque.client.startRegistration({ password });
const registrationChallenge = await post("/api/opaque/registration/start", {
  Email: email, Name: accountName, MasterKey: masterKey, InviteCode: "",
  Request: registrationStart.registrationRequest,
}, csrf);
const registrationResult = opaque.client.finishRegistration({
  clientRegistrationState: registrationStart.clientRegistrationState,
  registrationResponse: registrationChallenge.Response,
  password, identifiers: clientIdentity,
});
const exportKey = decodeBase64(registrationResult.exportKey);
const encryptedIdentity = encodeBase64(await encryptIdentityBundle(exportKey, registrationChallenge.AccountID, identity.bundle));
const created = await post("/api/opaque/registration/finish", {
  AccountID: registrationChallenge.AccountID, Email: email, Name: accountName,
  MasterKey: masterKey, InviteCode: "", IdentityID: identity.id,
  Record: registrationResult.registrationRecord, EncryptedIdentity: encryptedIdentity,
}, csrf);
assert.equal(created.User.Email, email);
assert.ok(cookies.has("sealr_session"), "registration creates an authenticated session cookie");

const authenticated = await fetch(new URL("/", origin), { headers: { Cookie: cookieHeader() }, cache: "no-store" });
assert.match(await authenticated.text(), /Projects/);

cookies.delete("sealr_session");
const loginStart = opaque.client.startLogin({ password });
const loginChallenge = await post("/api/opaque/login/start", {
  Email: email, Request: loginStart.startLoginRequest,
}, csrf);
const loginResult = opaque.client.finishLogin({
  clientLoginState: loginStart.clientLoginState,
  loginResponse: loginChallenge.Response,
  password, identifiers: clientIdentity,
});
assert.ok(loginResult, "browser accepts the OPAQUE login response");
assert.equal(loginResult.exportKey, registrationResult.exportKey, "password returns the same account export key");
const loggedIn = await post("/api/opaque/login/finish", {
  Token: loginChallenge.Token, Request: loginResult.finishLoginRequest,
}, csrf);
assert.equal(loggedIn.User.ID, created.User.ID);
assert.equal(loggedIn.IdentityID, identity.id);
const unlocked = await decryptIdentityBundle(decodeBase64(loginResult.exportKey), loggedIn.User.ID,
  decodeBase64(loggedIn.EncryptedIdentity));
assert.equal(unlocked.id, identity.id);
assert.ok(cookies.has("sealr_session"), "successful login creates an authenticated session cookie");
assert.ok(requestBodies.every(body => !body.includes(password)), "raw password never enters an HTTP request body");
const editorEmail = `editor-${email}`;
const project = "browser-secrets-smoke";
const createProject = await fetch(new URL("/projects", origin), {
  method: "POST", redirect: "manual", headers: { Cookie: cookieHeader(), "Content-Type": "application/x-www-form-urlencoded" },
  body: new URLSearchParams({ csrf_token: csrf, name: "Browser secrets smoke" }),
});
assert.equal(createProject.status, 303, "super admin creates a project by name");
const path = createProject.headers.get("location");
assert.equal(path, `/projects/${project}`);
const manageHTML = (await get(path)).text();
assert.match(manageHTML, /members-table/);
assert.match(manageHTML, /Archive project/);
assert.doesNotMatch(manageHTML, /Update project/);
assert.doesNotMatch(manageHTML, /\/projects\/browser-secrets-smoke\/update/);
const inviteResponse = await fetch(new URL(`/projects/${project}/invite`, origin), {
  method: "POST", redirect: "manual", headers: { Cookie: cookieHeader(), "Content-Type": "application/x-www-form-urlencoded" },
  body: new URLSearchParams({ csrf_token: csrf, email: editorEmail, role: "admin" }),
});
assert.equal(inviteResponse.status, 303, "super admin invites the project admin");
const invitedHTML = (await get(path)).text();
const inviteCode = invitedHTML.match(/\/invite\/([A-Za-z0-9_-]+)/)?.[1];
assert.ok(inviteCode, "manage page shows the editor invitation link");
assert.match(await (await get("/")).text(), /All projects/);
async function secretRequest(request, expectedStatus) {
  return post(`/api/projects/${project}/secrets`, { Request: request }, csrf, expectedStatus);
}
await secretRequest(await signedV2Request(unlocked, project, null), 403);
cookies.delete("sealr_session");

const editor = await createAccountIdentity();
const editorStart = opaque.client.startRegistration({ password });
const editorInput = { Email: editorEmail, Name: "Smoke Project Admin", MasterKey: "", InviteCode: inviteCode };
const editorChallenge = await post("/api/opaque/registration/start", {
  ...editorInput, Request: editorStart.registrationRequest,
}, csrf);
const editorRegistration = opaque.client.finishRegistration({
  clientRegistrationState: editorStart.clientRegistrationState,
  registrationResponse: editorChallenge.Response, password,
  identifiers: { client: editorEmail, server: "sealr" },
});
const editorBundle = await encryptIdentityBundle(decodeBase64(editorRegistration.exportKey), editorChallenge.AccountID, editor.bundle);
await post("/api/opaque/registration/finish", {
  ...editorInput, AccountID: editorChallenge.AccountID, IdentityID: editor.id,
  Record: editorRegistration.registrationRecord, EncryptedIdentity: encodeBase64(editorBundle),
}, csrf);

assert.ok(cookies.get("sealr_session"));
const memberPage = await get(path);
assert.match(await memberPage.text(), /data-secrets data-project="browser-secrets-smoke" data-write="true"/);
const projectAdmin = await decryptIdentityBundle(decodeBase64(editorRegistration.exportKey), editorChallenge.AccountID, editorBundle);
const projectKey = crypto.getRandomValues(new Uint8Array(32));
const envelope = await wrapProjectKey(projectKey, project, projectAdmin.id);
const creation = await signedV2Request(projectAdmin, project, { Kind: "create", Target: projectAdmin.id, Role: "admin", Files: {},
  KeyGrants: [{ Member: projectAdmin.id, Envelope: encodeBase64(envelope) }] });
let events = (await secretRequest(creation)).events;
assert.equal(events.length, 1, "invited project admin initializes encrypted history");
const marker = "SYNTHETIC_BROWSER_SECRET_DO_NOT_STORE_PLAINTEXT";
const encryptedSnapshot = await encryptSnapshot(projectKey, project, "development", utf8Encoder.encode(JSON.stringify({ TOKEN: marker })));
const snapshot = await signedV2Request(projectAdmin, project, {
  Parent: await eventID(events.at(-1)), Kind: "snapshot", Environment: "development",
  Files: { development: encodeBase64(encryptedSnapshot) },
});
events = (await secretRequest(snapshot)).events;
assert.equal(events.length, 2, "project admin appends an encrypted snapshot");
const loaded = await decryptSnapshot(projectKey, project, "development", decodeBase64(events.at(-1).Files.development));
assert.equal(JSON.parse(utf8Decoder.decode(loaded)).TOKEN, marker, "browser decrypts the saved project secret");
assert.ok(requestBodies.every(body => !body.includes(marker)), "plaintext secret never enters an API request body");
console.log("OPAQUE browser signup/login and encrypted project secret smoke passed");
