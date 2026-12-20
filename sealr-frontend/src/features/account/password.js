import * as opaque from "@serenity-kit/opaque";
import { decodeBase64, encodeBase64, decryptIdentityBundle, encryptIdentityBundle } from "../../shared/crypto.js";

async function post(path, value, csrfToken) {
  const response = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-CSRF-Token": csrfToken },
    credentials: "same-origin",
    cache: "no-store",
    body: JSON.stringify(value),
  });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error || "Request failed. Try again.");
  return body;
}

async function rotate(form, current, next) {
  const accountID = sessionStorage.getItem("sealr.account-id");
  const exportKey = sessionStorage.getItem("sealr.export-key");
  const encrypted = sessionStorage.getItem("sealr.encrypted-identity");
  if (!accountID || !exportKey || !encrypted) throw new Error("Sign in again to update your password.");

  const bundle = await decryptIdentityBundle(decodeBase64(exportKey), accountID, decodeBase64(encrypted));
  const csrf = form.elements.csrf_token.value;
  const start = opaque.client.startLogin({ password: current });
  const registration = opaque.client.startRegistration({ password: next });
  const challenge = await post("/api/account/password/start", {
    CurrentLoginRequest: start.startLoginRequest,
    NewRegistrationRequest: registration.registrationRequest,
  }, csrf);

  const loginFinish = opaque.client.finishLogin({
    clientLoginState: start.clientLoginState,
    loginResponse: decodeBase64(challenge.loginResponse),
    password: current,
  });
  if (!loginFinish) throw new Error("Current password is incorrect.");

  const registrationResult = opaque.client.finishRegistration({
    clientRegistrationState: registration.clientRegistrationState,
    registrationResponse: decodeBase64(challenge.registrationResponse),
    password: next,
  });
  const newIdentity = await encryptIdentityBundle(decodeBase64(registrationResult.exportKey), accountID, bundle);
  await post("/api/account/password/finish", {
    LoginToken: challenge.loginToken,
    LoginFinishRequest: loginFinish.finishLoginRequest,
    RegistrationRecord: registrationResult.registrationRecord,
    EncryptedIdentity: encodeBase64(newIdentity),
  }, csrf);

  sessionStorage.setItem("sealr.export-key", registrationResult.exportKey);
  sessionStorage.setItem("sealr.encrypted-identity", encodeBase64(newIdentity));
}

export function initPasswordChange() {
for (const form of document.querySelectorAll("form[data-password-change]")) {
  form.addEventListener("submit", async event => {
    event.preventDefault();
    const current = form.elements.current_password.value;
    const next = form.elements.new_password.value;
    const error = form.querySelector("[data-password-error]");
    const status = form.querySelector("[data-password-status]");
    const button = form.querySelector('button[type="submit"]');
    error.hidden = true;
    status.hidden = false;
    status.textContent = "Updating password…";
    button.disabled = true;
    try {
      await opaque.ready;
      await rotate(form, current, next);
      form.reset();
      window.location.assign("/?notice=password-updated");
    } catch (cause) {
      error.textContent = cause instanceof Error ? cause.message : "Could not update the password.";
      error.hidden = false;
      status.hidden = true;
      button.disabled = false;
    }
  });
}

}
