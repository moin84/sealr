// Only literals in tagged templates are markup. API fields are text, even
// when inserted into quoted attributes. Keep URL prefixes in the literals.
class Fragment {
  constructor(text) { this.text = text; }
}

const entities = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };

function escape(value) {
  if (value instanceof Fragment) return value.text;
  if (Array.isArray(value)) return value.map(escape).join("");
  return String(value ?? "").replace(/[&<>"']/g, c => entities[c]);
}

export function html(parts, ...values) {
  let text = parts[0];
  values.forEach((value, i) => { text += escape(value) + parts[i + 1]; });
  return new Fragment(text);
}

export function csrf(data) {
  return html`<input type="hidden" name="csrf_token" value="${data.CSRF}">`;
}
