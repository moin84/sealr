// .env parsing/writing, matching cli/internal/envfile: values are literal,
// with no $VARIABLE interpolation, so secrets containing "$" survive.

export type Pair = { key: string; value: string };

const KEY_RE = /^[A-Za-z_][A-Za-z0-9_.-]*$/;

export function parseEnv(data: string): Pair[] {
  const lines = data.replace(/\r\n/g, "\n").split("\n");
  const out: Pair[] = [];
  const index = new Map<string, number>();
  for (let i = 0; i < lines.length; i++) {
    const lineNo = i + 1;
    let line = lines[i].trim();
    if (line === "" || line.startsWith("#")) continue;
    if (line.startsWith("export ")) line = line.slice(7);
    const eq = line.indexOf("=");
    if (eq < 0) throw new Error(`Line ${lineNo}: expected KEY=VALUE`);
    const key = line.slice(0, eq).trim();
    if (!KEY_RE.test(key)) throw new Error(`Line ${lineNo}: invalid key "${key}"`);
    const rest = line.slice(eq + 1).replace(/^[ \t]+/, "");

    let value: string;
    if (rest.startsWith("'")) {
      const end = rest.indexOf("'", 1);
      if (end < 0) throw new Error(`Line ${lineNo}: unterminated single quote`);
      value = rest.slice(1, end);
    } else if (rest.startsWith('"')) {
      let raw = rest.slice(1);
      for (;;) {
        const v = unescapeUntilQuote(raw);
        if (v !== null) {
          value = v;
          break;
        }
        i++;
        if (i >= lines.length) throw new Error(`Line ${lineNo}: unterminated double quote`);
        raw += "\n" + lines[i];
      }
    } else {
      value = rest;
      const c = value.indexOf(" #");
      if (c >= 0) value = value.slice(0, c);
      value = value.trim();
    }

    const j = index.get(key);
    if (j !== undefined) out[j].value = value;
    else {
      index.set(key, out.length);
      out.push({ key, value });
    }
  }
  return out;
}

function unescapeUntilQuote(s: string): string | null {
  let b = "";
  for (let i = 0; i < s.length; i++) {
    const c = s[i];
    if (c === '"') return b;
    if (c !== "\\") {
      b += c;
      continue;
    }
    if (i + 1 >= s.length) {
      b += "\\";
      continue;
    }
    const n = s[++i];
    if (n === "n") b += "\n";
    else if (n === "r") b += "\r";
    else if (n === "t") b += "\t";
    else if (`"\\$\`'`.includes(n)) b += n;
    else b += "\\" + n;
  }
  return null;
}

export function marshalEnv(pairs: Pair[]): string {
  return [...pairs]
    .sort((a, b) => (a.key < b.key ? -1 : a.key > b.key ? 1 : 0))
    .map((p) => {
      const v = p.value.replace(/[\\"\n\r$`]/g, (c) =>
        ({ "\\": "\\\\", '"': '\\"', "\n": "\\n", "\r": "\\r", $: "\\$", "`": "\\`" })[c]!,
      );
      return `${p.key}="${v}"\n`;
    })
    .join("");
}

export type EnvDiff = { added: string[]; updated: string[]; removed: string[] };

export function diffEnv(current: Pair[], next: Pair[]): EnvDiff {
  const cur = new Map(current.map((p) => [p.key, p.value]));
  const nxt = new Map(next.map((p) => [p.key, p.value]));
  const added: string[] = [];
  const updated: string[] = [];
  const removed: string[] = [];
  for (const [k, v] of nxt) {
    if (!cur.has(k)) added.push(k);
    else if (cur.get(k) !== v) updated.push(k);
  }
  for (const k of cur.keys()) if (!nxt.has(k)) removed.push(k);
  return { added: added.sort(), updated: updated.sort(), removed: removed.sort() };
}
