import {
  decodeBase64, decryptIdentityBundle, decryptSnapshot,
  encodeBase64, encryptSnapshot, eventID, signedV2Request, unwrapProjectKey,
  wrapProjectKey, utf8Decoder, utf8Encoder,
} from "../../../shared/crypto.js";
import { describeHistoryEvent } from "./secret-history.js";
import { filterSecretEntries } from "./secret-list.js";

export function initSecrets() {
const root = document.querySelector("[data-secrets]");
if (root) {
  const project = root.dataset.project;
  const csrf = root.dataset.csrf;
  const select = root.querySelector("[data-environment]");
  const search = root.querySelector("[data-secret-search]");
  const secretList = root.querySelector("[data-secret-list]");
  const status = root.querySelector("[data-secrets-state]");
  const error = root.querySelector("[data-secret-error]");
  const historyList = root.querySelector("[data-secret-history]");
  const historyPanel = root.querySelector("#secret-history");
  const environmentModal = root.querySelector("[data-environment-modal]");
  const secretModal = root.querySelector("[data-secret-modal]");
  const memberNames = new Map([...document.querySelectorAll("[data-secret-member]")]
    .map(member => [member.dataset.identity, member.dataset.name]));
  let identity;
  let projectKey;
  let events = [];
  let currentGrants = new Map();
  let currentSecrets = {};
  let currentUpdated = new Map();
  let loaded = false;

  async function api(request) {
    const response = await fetch(`/api/projects/${encodeURIComponent(project)}/secrets`, {
      method: "POST", credentials: "same-origin", cache: "no-store",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify({ Request: request }),
    });
    const result = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(result.error || "Could not load project secrets.");
    return result.events || [];
  }

  function renderSecrets() {
    const query = search.value.trim();
    const entries = filterSecretEntries(currentSecrets, query);
    if (!entries.length) {
      const row = document.createElement("tr");
      const cell = document.createElement("td");
      cell.colSpan = 4;
      cell.className = "secret-empty";
      cell.textContent = query ? "No keys match your search." : "No secrets in this environment yet.";
      row.append(cell);
      secretList.replaceChildren(row);
      return;
    }
    secretList.replaceChildren(...entries.map(([key, value]) => {
      const row = document.createElement("tr");
      const keyCell = document.createElement("td");
      const valueCell = document.createElement("td");
      const updatedCell = document.createElement("td");
      const actionsCell = document.createElement("td");
      const keyText = document.createElement("code");
      const valueText = document.createElement("span");
      keyText.textContent = key;
      valueText.className = "secret-value";
      valueText.textContent = value;
      keyCell.append(keyText);
      valueCell.append(valueText);
      const updatedAt = currentUpdated.get(key);
      if (updatedAt) {
        const time = document.createElement("time");
        time.className = "secret-updated";
        time.dateTime = new Date(updatedAt * 1000).toISOString();
        time.textContent = new Date(updatedAt * 1000).toLocaleString();
        updatedCell.append(time);
      } else {
        updatedCell.textContent = "—";
      }
      const actions = document.createElement("div");
      actions.className = "secret-row-actions";
      const copy = document.createElement("button");
      copy.type = "button";
      copy.className = "btn btn-quiet";
      copy.dataset.secretCopy = key;
      copy.textContent = "Copy";
      copy.setAttribute("aria-label", `Copy value for ${key}`);
      actions.append(copy);
      if (root.dataset.write === "true") {
        const edit = document.createElement("button");
        edit.type = "button";
        edit.className = "btn btn-quiet";
        edit.dataset.secretEdit = key;
        edit.textContent = "Edit";
        edit.setAttribute("aria-label", `Edit secret ${key}`);
        actions.append(edit);
      }
      actionsCell.append(actions);
      row.append(keyCell, valueCell, updatedCell, actionsCell);
      return row;
    }));
  }

  function renderRestricted() {
    projectKey = undefined;
    loaded = false;
    currentSecrets = {};
    currentUpdated = new Map();
    select.replaceChildren(new Option("Environment", ""));
    for (const control of [select, search, ...root.querySelectorAll("[data-open-environment], [data-open-secret]")]) {
      control.disabled = true;
    }
    document.querySelectorAll("[data-grant-key]").forEach(button => { button.hidden = true; });
    secretList.replaceChildren(root.querySelector("[data-restricted-row]").content.cloneNode(true));
    historyList.replaceChildren(Object.assign(document.createElement("li"), {
      textContent: "A project admin must grant a key before this history can be decrypted.",
    }));
    status.textContent = "Restricted";
  }

  async function read() {
    events = await api(await signedV2Request(identity, project, null));
    let grants = new Map();
    for (const event of events) {
      if (event.Kind === "create" || event.Kind === "grant") {
        for (const item of event.KeyGrants || []) grants.set(item.Member, item);
      } else if (event.Kind === "remove") {
        grants = new Map((event.KeyGrants || []).map(item => [item.Member, item]));
      }
    }
    currentGrants = grants;
    const grant = grants.get(identity.id);
    if (!grant) {
      renderRestricted();
      return false;
    }
    projectKey = await unwrapProjectKey(decodeBase64(grant.Envelope), project, identity.id, identity.encryptionPrivate);
    select.disabled = false;
    search.disabled = false;
    const addEnvironment = root.querySelector("[data-open-environment]");
    if (addEnvironment) addEnvironment.disabled = false;
    const environments = new Map();
    for (const event of events) {
      if (event.Kind === "snapshot" && event.Environment && event.Files?.[event.Environment]) {
        environments.set(event.Environment, decodeBase64(event.Files[event.Environment]));
      }
    }
    const selected = select.value;
    select.replaceChildren(...[...environments.keys()].sort().map(name => new Option(name, name)));
    if (!environments.size) {
      select.add(new Option("No environments", ""));
      currentSecrets = {};
      currentUpdated = new Map();
    } else {
      select.value = environments.has(selected) ? selected : select.options[0].value;
      const environment = select.value;
      const previous = {};
      currentUpdated = new Map();
      for (const event of events) {
        if (event.Kind !== "snapshot" || event.Environment !== environment || !event.Files?.[environment]) continue;
        const snapshot = await decryptSnapshot(projectKey, project, environment, decodeBase64(event.Files[environment]));
        const values = JSON.parse(utf8Decoder.decode(snapshot));
        for (const [key, value] of Object.entries(values)) {
          if (!Object.hasOwn(previous, key) || previous[key] !== value) currentUpdated.set(key, event.Time);
        }
        for (const key of Object.keys(previous)) {
          if (!Object.hasOwn(values, key)) currentUpdated.delete(key);
        }
        for (const key of Object.keys(previous)) delete previous[key];
        Object.assign(previous, values);
      }
      currentSecrets = previous;
    }
    const addSecretButton = root.querySelector("[data-open-secret]");
    if (addSecretButton) addSecretButton.disabled = !environments.size;
    renderSecrets();
    const historyItems = events.slice().reverse().map(event => {
      const item = document.createElement("li");
      const heading = document.createElement("span");
      const description = describeHistoryEvent(event, memberNames);
      heading.textContent = `${description} · ${new Date(event.Time * 1000).toLocaleString()} · ${memberNames.get(event.Author) || event.Author.slice(0, 12)}`;
      item.append(heading);
      if (event.Kind === "snapshot") {
        const preview = document.createElement("pre");
        preview.className = "history-preview";
        preview.hidden = true;
        item.append(" ");
        const view = document.createElement("button");
        view.type = "button";
        view.className = "btn btn-quiet";
        view.textContent = "View previous values";
        view.setAttribute("aria-expanded", "false");
        view.addEventListener("click", async () => {
          try {
            if (preview.hidden) {
              const encrypted = decodeBase64(event.Files[event.Environment]);
              const plaintext = await decryptSnapshot(projectKey, project, event.Environment, encrypted);
              preview.textContent = JSON.stringify(JSON.parse(utf8Decoder.decode(plaintext)), null, 2);
              preview.hidden = false;
              view.textContent = "Hide previous values";
              view.setAttribute("aria-expanded", "true");
            } else {
              preview.textContent = "";
              preview.hidden = true;
              view.textContent = "View previous values";
              view.setAttribute("aria-expanded", "false");
            }
          } catch (cause) { showError(cause); }
        });
        item.append(view, preview);
      }
      if (root.dataset.write === "true" && event.Kind === "snapshot") {
        const restore = document.createElement("button");
        restore.type = "button";
        restore.className = "btn btn-quiet";
        restore.textContent = "Restore";
        restore.addEventListener("click", async () => {
          try {
            const encrypted = event.Files[event.Environment];
            select.value = event.Environment;
            await append({ Kind: "snapshot", Environment: event.Environment, Files: { [event.Environment]: encrypted } });
          } catch (cause) { showError(cause); }
        });
        item.append(" ", restore);
      }
      return item;
    });
    if (!historyItems.length) {
      const empty = document.createElement("li");
      empty.textContent = "No history yet.";
      historyItems.push(empty);
    }
    historyList.replaceChildren(...historyItems);
    const granted = new Set(grants.keys());
    document.querySelectorAll("[data-grant-key]").forEach(button => {
      button.hidden = granted.has(button.dataset.member);
    });
    status.textContent = `${environments.size} environment${environments.size === 1 ? "" : "s"}`;
    root.querySelector("[data-secrets-head]").textContent = events.length ? await eventID(events.at(-1)) : "No revisions yet";
    loaded = true;
    return true;
  }

  async function append(fields) {
    const parent = events.length ? await eventID(events.at(-1)) : "";
    await api(await signedV2Request(identity, project, { ...fields, Parent: parent }));
    await read();
  }

  async function initialize() {
    if (root.dataset.hasHistory === "true" && root.dataset.hasKey !== "true") {
      renderRestricted();
      return;
    }
    const accountID = sessionStorage.getItem("sealr.account-id");
    const exportKey = sessionStorage.getItem("sealr.export-key");
    const encrypted = sessionStorage.getItem("sealr.encrypted-identity");
    if (!accountID || !exportKey || !encrypted) throw new Error("Unlock this account again to use project secrets.");
    identity = await decryptIdentityBundle(decodeBase64(exportKey), accountID, decodeBase64(encrypted));
    await read();
    if (!events.length && root.dataset.canInitialize === "true") {
      projectKey = crypto.getRandomValues(new Uint8Array(32));
      const envelope = await wrapProjectKey(projectKey, project, identity.id);
      await append({ Kind: "create", Target: identity.id, Role: "admin", Files: {},
        KeyGrants: [{ Member: identity.id, Envelope: encodeBase64(envelope) }] });
    }
  }

  select.addEventListener("change", async () => {
    if (!loaded || !select.value) return;
    try { await read(); }
    catch (cause) { showError(cause); }
  });

  function openModal(modal, focusSelector) {
    if (!modal) return;
    modal.hidden = false;
    modal.querySelector(focusSelector)?.focus();
  }

  function closeModal(modal) {
    if (modal) modal.hidden = true;
  }

  root.querySelector("[data-open-environment]")?.addEventListener("click", () => {
    const form = root.querySelector("[data-environment-form]");
    form.reset();
    form.querySelector("[data-environment-error]").hidden = true;
    openModal(environmentModal, "input");
  });
  root.querySelector("[data-open-secret]")?.addEventListener("click", () => {
    const form = root.querySelector("[data-secret-form]");
    form.reset();
    form.querySelector("[data-secret-form-error]").hidden = true;
    root.querySelector("#add-secret-title").textContent = "Add or update secret";
    form.querySelector('button[type="submit"]').textContent = "Save secret";
    openModal(secretModal, "input");
  });
  root.addEventListener("click", async event => {
    const copy = event.target.closest("[data-secret-copy]");
    if (copy) {
      try {
        await navigator.clipboard.writeText(currentSecrets[copy.dataset.secretCopy]);
        copy.textContent = "Copied";
        window.setTimeout(() => { copy.textContent = "Copy"; }, 1500);
      } catch (cause) { showError(cause); }
      return;
    }
    const edit = event.target.closest("[data-secret-edit]");
    if (!edit) return;
    const key = edit.dataset.secretEdit;
    const form = root.querySelector("[data-secret-form]");
    form.reset();
    form.elements.key.value = key;
    form.elements.value.value = currentSecrets[key];
    form.querySelector("[data-secret-form-error]").hidden = true;
    root.querySelector("#add-secret-title").textContent = "Update secret";
    form.querySelector('button[type="submit"]').textContent = "Save changes";
    openModal(secretModal, "textarea");
  });
  root.querySelectorAll("[data-close-secret-modal]").forEach(button => button.addEventListener("click", () => {
    closeModal(environmentModal);
    closeModal(secretModal);
  }));
  document.addEventListener("keydown", event => {
    if (event.key === "Escape") {
      closeModal(environmentModal);
      closeModal(secretModal);
    }
  });

  root.querySelector("[data-environment-form]")?.addEventListener("submit", async event => {
    event.preventDefault();
    const form = event.currentTarget;
    const name = form.elements.environment.value.trim();
    const formError = form.querySelector("[data-environment-error]");
    if (!/^[a-z][a-z0-9-]{0,31}$/.test(name)) {
      formError.textContent = "Use lowercase letters, numbers, or hyphens, starting with a letter.";
      formError.hidden = false;
      return;
    }
    if ([...select.options].some(option => option.value === name)) {
      formError.textContent = "That environment already exists.";
      formError.hidden = false;
      return;
    }
    const button = form.querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      const encrypted = await encryptSnapshot(projectKey, project, name, utf8Encoder.encode("{}"));
      await append({ Kind: "snapshot", Environment: name, Files: { [name]: encodeBase64(encrypted) } });
      select.value = name;
      await read();
      closeModal(environmentModal);
      form.reset();
    } catch (cause) { formError.textContent = cause.message; formError.hidden = false; }
    finally { button.disabled = false; }
  });

  root.querySelector("[data-secret-form]")?.addEventListener("submit", async event => {
    event.preventDefault();
    const form = event.currentTarget;
    const key = form.elements.key.value.trim();
    const value = form.elements.value.value;
    const formError = form.querySelector("[data-secret-form-error]");
    if (!key || key.length > 256 || /[\u0000-\u001f\u007f]/.test(key)) {
      formError.textContent = "Enter a key up to 256 characters without control characters.";
      formError.hidden = false;
      return;
    }
    if (!select.value) {
      formError.textContent = "Create an environment before adding a secret.";
      formError.hidden = false;
      return;
    }
    const button = form.querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      const values = { ...currentSecrets, [key]: value };
      const encrypted = await encryptSnapshot(projectKey, project, select.value, utf8Encoder.encode(JSON.stringify(values)));
      await append({ Kind: "snapshot", Environment: select.value, Files: { [select.value]: encodeBase64(encrypted) } });
      closeModal(secretModal);
      form.reset();
    } catch (cause) { formError.textContent = cause.message; formError.hidden = false; }
    finally { button.disabled = false; }
  });

  search.addEventListener("input", renderSecrets);
  root.querySelector("[data-open-history]")?.addEventListener("click", event => {
    historyPanel.open = !historyPanel.open;
    event.currentTarget.setAttribute("aria-expanded", String(historyPanel.open));
    if (historyPanel.open) historyPanel.scrollIntoView({ behavior: "smooth", block: "start" });
  });
  historyPanel.addEventListener("toggle", () => {
    root.querySelector("[data-open-history]")?.setAttribute("aria-expanded", String(historyPanel.open));
  });

  document.addEventListener("click", async event => {
    const button = event.target.closest("[data-grant-key]");
    if (!button) return;
    button.disabled = true;
    try {
      const target = button.dataset.member;
      const envelope = await wrapProjectKey(projectKey, project, target);
      await append({ Kind: "grant", Target: target, Role: button.dataset.role,
        Files: {}, KeyGrants: [{ Member: target, Envelope: encodeBase64(envelope) }] });
      const requestRow = button.closest("[data-access-request]");
      if (requestRow) {
        requestRow.querySelector("[data-request-status]").textContent = "Granted";
        button.hidden = true;
      }
    } catch (cause) { showError(cause); }
    finally { button.disabled = false; }
  });

  document.addEventListener("submit", async event => {
    const roleForm = event.target.closest("[data-secret-role]");
    const removeForm = event.target.closest("[data-secret-remove]");
    if (!roleForm && !removeForm) return;
    event.preventDefault();
    const form = roleForm || removeForm;
    const button = form.querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      if (roleForm) {
        await append({ Kind: "role", Target: roleForm.dataset.target, Role: roleForm.elements.role.value });
      } else {
        const target = removeForm.dataset.target;
        const memberName = removeForm.dataset.name;
        if (!window.confirm(`Remove ${memberName} and rotate the project key? They will lose access to future project data.`)) return;
        const knownMembers = new Map([...document.querySelectorAll("[data-secret-member]")]
          .map(member => [member.dataset.identity, member]));
        const members = [...currentGrants.keys()]
          .filter(memberID => memberID !== target)
          .map(memberID => knownMembers.get(memberID))
          .filter(Boolean);
        const newKey = crypto.getRandomValues(new Uint8Array(32));
        const latest = new Map();
        for (const item of events) {
          if (item.Kind === "snapshot" && item.Files?.[item.Environment]) {
            latest.set(item.Environment, decodeBase64(item.Files[item.Environment]));
          }
        }
        const files = {};
        for (const [environment, encrypted] of latest) {
          const plaintext = await decryptSnapshot(projectKey, project, environment, encrypted);
          const rotated = await encryptSnapshot(newKey, project, environment, plaintext);
          files[environment] = encodeBase64(rotated);
        }
        const keyGrants = await Promise.all(members.map(async member => ({
          Member: member.dataset.identity,
          Envelope: encodeBase64(await wrapProjectKey(newKey, project, member.dataset.identity)),
        })));
        await append({ Kind: "remove", Target: target, Role: "remove", Files: files, KeyGrants: keyGrants });
      }
      window.location.reload();
    } catch (cause) { showError(cause); }
    finally { button.disabled = false; }
  });

  function showError(cause) {
    error.textContent = cause instanceof Error ? cause.message : "Could not load project secrets.";
    error.hidden = false;
    status.textContent = "Unavailable";
  }

  initialize().catch(showError);
}

}
