import * as opaque from "@serenity-kit/opaque";
import { createAccountIdentity, decodeBase64, encodeBase64, encryptIdentityBundle } from "../../shared/crypto.js";

const identifiers = email => ({ client: email.trim().toLowerCase(), server: "sealr" });

async function post(path, value, csrf) {
  const response = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
    credentials: "same-origin",
    cache: "no-store",
    body: JSON.stringify(value),
  });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error || "Request failed. Try again.");
  return body;
}

function rememberIdentity(accountID, exportKey, encryptedIdentity) {
  sessionStorage.setItem("sealr.account-id", accountID);
  sessionStorage.setItem("sealr.export-key", exportKey);
  sessionStorage.setItem("sealr.encrypted-identity", encryptedIdentity);
}

async function register(form, password, csrf, flow) {
  const email = form.elements.email.value.trim().toLowerCase();
  const name = form.elements.name.value.trim();
  const identity = await createAccountIdentity();
  const registration = opaque.client.startRegistration({ password });
  const challenge = await post("/api/opaque/registration/start", {
    Email: email,
    Name: name,
    MasterKey: form.elements.master_key?.value || "",
    InviteCode: form.elements.invite_code?.value || "",
    Request: registration.registrationRequest,
  }, csrf);
  const result = opaque.client.finishRegistration({
    clientRegistrationState: registration.clientRegistrationState,
    registrationResponse: challenge.Response,
    password,
    identifiers: identifiers(email),
  });
  const exportKey = decodeBase64(result.exportKey);
  const encryptedIdentity = await encryptIdentityBundle(exportKey, challenge.AccountID, identity.bundle);
  const encodedIdentity = encodeBase64(encryptedIdentity);
  const completed = await post("/api/opaque/registration/finish", {
    AccountID: challenge.AccountID,
    Email: email,
    Name: name,
    MasterKey: form.elements.master_key?.value || "",
    InviteCode: form.elements.invite_code?.value || "",
    IdentityID: identity.id,
    Record: result.registrationRecord,
    EncryptedIdentity: encodedIdentity,
  }, csrf);
  rememberIdentity(completed.User.ID, result.exportKey, encodedIdentity);
  return flow === "invite" ? "/" : "/";
}

async function login(form, password, csrf) {
  const email = form.elements.email.value.trim().toLowerCase();
  const start = opaque.client.startLogin({ password });
  const challenge = await post("/api/opaque/login/start", {
    Email: email,
    Request: start.startLoginRequest,
  }, csrf);
  const result = opaque.client.finishLogin({
    clientLoginState: start.clientLoginState,
    loginResponse: challenge.Response,
    password,
    identifiers: identifiers(email),
  });
  if (!result) throw new Error("Invalid email or password.");
  const completed = await post("/api/opaque/login/finish", {
    Token: challenge.Token,
    Request: result.finishLoginRequest,
  }, csrf);
  const encryptedIdentity = encodeBase64(decodeBase64(completed.EncryptedIdentity));
  // Verify the bundle before saving the client-only OPAQUE export key.
  const { decryptIdentityBundle } = await import("../../shared/crypto.js");
  await decryptIdentityBundle(decodeBase64(result.exportKey), completed.User.ID, decodeBase64(encryptedIdentity));
  rememberIdentity(completed.User.ID, result.exportKey, encryptedIdentity);
  return "/";
}

export function initOpaqueAuth() {
for (const form of document.querySelectorAll("form[data-opaque-auth]")) {
  form.addEventListener("submit", async event => {
    event.preventDefault();
    const passwordField = form.querySelector("[data-opaque-password]");
    const error = form.querySelector("[data-opaque-error]");
    const status = form.querySelector("[data-opaque-status]");
    const button = form.querySelector('button[type="submit"]');
    const password = passwordField.value;
    passwordField.value = "";
    error.hidden = true;
    status.hidden = false;
    status.textContent = "Securing your account…";
    button.disabled = true;
    try {
      await opaque.ready;
      const csrf = form.elements.csrf_token.value;
      const flow = form.dataset.flow;
      const next = flow === "login" ? await login(form, password, csrf) : await register(form, password, csrf, flow);
      window.location.assign(next);
    } catch (cause) {
      error.textContent = cause instanceof Error ? cause.message : "Could not complete secure sign-in.";
      error.hidden = false;
      status.hidden = true;
      button.disabled = false;
      passwordField.focus();
    }
  });
}

}
