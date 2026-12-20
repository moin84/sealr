import * as opaque from "@serenity-kit/opaque";
import { readFile, writeFile } from "node:fs/promises";

await opaque.ready;
const [stage, path] = process.argv.slice(2);
if (!stage || !path) throw new Error("usage: opaque-interop-client.mjs STAGE FIXTURE");
const accountID = "acct_opaque_interop_test";
const password = "synthetic-opaque-password";
const identifiers = { client: accountID, server: "sealr-opaque-interop" };
let fixture = {};
try { fixture = JSON.parse(await readFile(path, "utf8")); } catch (error) { if (error.code !== "ENOENT") throw error; }

if (stage === "registration-start") {
  const start = opaque.client.startRegistration({ password });
  fixture.accountID = accountID;
  fixture.password = password;
  fixture.identifiers = identifiers;
  fixture.registrationState = start.clientRegistrationState;
  fixture.registrationRequest = start.registrationRequest;
} else if (stage === "registration-finish") {
  const registration = opaque.client.finishRegistration({
    clientRegistrationState: fixture.registrationState,
    registrationResponse: fixture.registrationResponse,
    password,
    identifiers,
  });
  fixture.registrationRecord = registration.registrationRecord;
  fixture.registrationExportKey = registration.exportKey;
  const login = opaque.client.startLogin({ password });
  fixture.loginState = login.clientLoginState;
  fixture.startLoginRequest = login.startLoginRequest;
} else if (stage === "login-finish") {
  const result = opaque.client.finishLogin({
    clientLoginState: fixture.loginState,
    loginResponse: fixture.loginResponse,
    password,
    identifiers,
  });
  if (!result) throw new Error("OPAQUE client rejected server login response");
  fixture.finishLoginRequest = result.finishLoginRequest;
  fixture.loginExportKey = result.exportKey;
  if (fixture.registrationExportKey !== fixture.loginExportKey) throw new Error("OPAQUE export key changed after login");
} else {
  throw new Error(`unknown OPAQUE stage ${stage}`);
}

await writeFile(path, JSON.stringify(fixture), { mode: 0o600 });
