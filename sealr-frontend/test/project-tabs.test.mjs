import assert from "node:assert/strict";
import test from "node:test";
import { setupProjectTabs } from "../src/features/projects/tabs.js";

function fixture() {
  const panels = new Map(["secrets", "members"].map(id => [id, { hidden: false }]));
  const tabs = ["secrets", "members"].map(id => ({
    attributes: new Map([["aria-controls", id]]),
    handlers: {},
    setAttribute(name, value) { this.attributes.set(name, value); },
    getAttribute(name) { return this.attributes.get(name); },
    addEventListener(name, handler) { this.handlers[name] = handler; },
    focus() { this.focused = true; },
  }));
  const doc = {
    querySelectorAll() { return tabs; },
    getElementById(id) { return panels.get(id); },
  };
  return { doc, tabs, panels };
}

test("project tabs switch panels and support arrow-key navigation", () => {
  const { doc, tabs, panels } = fixture();
  setupProjectTabs(doc);
  assert.equal(tabs[0].getAttribute("aria-selected"), "true");
  assert.equal(panels.get("secrets").hidden, false);
  assert.equal(panels.get("members").hidden, true);

  tabs[1].handlers.click();
  assert.equal(tabs[1].getAttribute("aria-selected"), "true");
  assert.equal(panels.get("secrets").hidden, true);
  assert.equal(panels.get("members").hidden, false);

  let prevented = false;
  tabs[1].handlers.keydown({ key: "ArrowLeft", preventDefault() { prevented = true; } });
  assert.equal(prevented, true);
  assert.equal(tabs[0].getAttribute("aria-selected"), "true");
  assert.equal(tabs[0].focused, true);
});

test("project tabs honor a direct panel hash", () => {
  const { doc, tabs, panels } = fixture();
  setupProjectTabs(doc, "#members");
  assert.equal(tabs[1].getAttribute("aria-selected"), "true");
  assert.equal(panels.get("members").hidden, false);
  assert.equal(panels.get("secrets").hidden, true);
});
