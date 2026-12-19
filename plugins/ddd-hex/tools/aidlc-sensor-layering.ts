import { existsSync, readdirSync, readFileSync, realpathSync, statSync } from "node:fs";
import { posix } from "node:path";

type Layer = "domain" | "application" | "infrastructure";

interface Finding {
  file: string;
  line: number;
  import: string;
  rule: string;
}

interface Specifier {
  value: string;
  line: number;
}

interface Scanned {
  code: string;
  strings: Specifier[];
}

interface Language {
  rawBacktick: boolean;
  extract: (scanned: Scanned) => Specifier[];
}

interface Flags {
  stage?: string;
  filePath?: string;
  root?: string;
}

const LAYERS: readonly Layer[] = ["domain", "application", "infrastructure"];

const FORBIDDEN: Record<Layer, readonly Layer[]> = {
  domain: ["application", "infrastructure"],
  application: ["infrastructure"],
  infrastructure: [],
};

const SKIPPED_DIRECTORIES = new Set(["node_modules", "vendor"]);

const GO_SINGLE = /\bimport\s*(?:[\w.]+\s+)?"(\d+)"/g;
const GO_BLOCK = /\bimport\s*\(([^)]*)\)/g;
const GO_BLOCK_ENTRY = /"(\d+)"/g;

const extractGo = (scanned: Scanned): Specifier[] => {
  const found: Array<{ at: number; spec: Specifier }> = [];
  for (const m of scanned.code.matchAll(GO_SINGLE)) {
    found.push({ at: m.index ?? 0, spec: scanned.strings[Number(m[1])] });
  }
  for (const block of scanned.code.matchAll(GO_BLOCK)) {
    for (const entry of block[1].matchAll(GO_BLOCK_ENTRY)) {
      found.push({ at: (block.index ?? 0) + (entry.index ?? 0), spec: scanned.strings[Number(entry[1])] });
    }
  }
  return found.sort((a, b) => a.at - b.at).map((f) => f.spec);
};

const ECMA_PATTERNS = [
  /\bfrom\s*"(\d+)"/g,
  /\bimport\s*"(\d+)"/g,
  /\brequire\s*\(\s*"(\d+)"/g,
  /\bimport\s*\(\s*"(\d+)"/g,
];

const extractEcma = (scanned: Scanned): Specifier[] => {
  const found: Array<{ at: number; spec: Specifier }> = [];
  for (const pattern of ECMA_PATTERNS) {
    for (const m of scanned.code.matchAll(pattern)) {
      found.push({ at: m.index ?? 0, spec: scanned.strings[Number(m[1])] });
    }
  }
  return found.sort((a, b) => a.at - b.at).map((f) => f.spec);
};

const GO: Language = { rawBacktick: true, extract: extractGo };
const ECMA: Language = { rawBacktick: false, extract: extractEcma };

const LANGUAGES: Record<string, Language> = {
  ".go": GO,
  ".ts": ECMA,
  ".tsx": ECMA,
  ".mts": ECMA,
  ".cts": ECMA,
  ".js": ECMA,
  ".jsx": ECMA,
  ".mjs": ECMA,
  ".cjs": ECMA,
};

function scan(source: string, language: Language): Scanned {
  const strings: Specifier[] = [];
  let code = "";
  let line = 1;
  let i = 0;
  const n = source.length;

  const newline = (): void => {
    line++;
    code += "\n";
  };

  const quoted = (quote: string): void => {
    const startLine = line;
    const raw = quote === "`" && language.rawBacktick;
    const template = quote === "`" && !raw;
    const multiline = quote === "`";
    let value = "";
    i++;
    while (i < n && source[i] !== quote) {
      const ch = source[i];
      if (ch === "\n") {
        if (!multiline) break;
        newline();
        value += ch;
        i++;
        continue;
      }
      if (ch === "\\" && !raw && i + 1 < n) {
        value += ch;
        i++;
        if (source[i] === "\n") newline();
        value += source[i];
        i++;
        continue;
      }
      if (template && ch === "$" && source[i + 1] === "{") {
        i += 2;
        region(true);
        continue;
      }
      value += ch;
      i++;
    }
    if (source[i] === quote) i++;
    strings.push({ value, line: startLine });
    code += `"${strings.length - 1}"`;
  };

  const region = (nested: boolean): void => {
    let depth = 0;
    while (i < n) {
      const c = source[i];
      const next = source[i + 1];
      if (c === "/" && next === "/") {
        while (i < n && source[i] !== "\n") i++;
        continue;
      }
      if (c === "/" && next === "*") {
        i += 2;
        while (i < n && !(source[i] === "*" && source[i + 1] === "/")) {
          if (source[i] === "\n") newline();
          i++;
        }
        i += 2;
        code += " ";
        continue;
      }
      if (c === '"' || c === "'" || c === "`") {
        quoted(c);
        continue;
      }
      if (nested && c === "{") depth++;
      if (nested && c === "}") {
        if (depth === 0) {
          i++;
          return;
        }
        depth--;
      }
      if (c === "\n") newline();
      else code += c;
      i++;
    }
  };

  region(false);
  return { code, strings };
}

const extensionOf = (file: string): string => {
  const base = file.slice(file.lastIndexOf("/") + 1);
  const dot = base.lastIndexOf(".");
  return dot < 0 ? "" : base.slice(dot);
};

const normalize = (path: string): string => path.replace(/\\/g, "/");

export function layerOf(relative: string): Layer | null {
  const segments = normalize(relative).split("/");
  segments.pop();
  for (let i = segments.length - 1; i >= 0; i--) {
    const hit = LAYERS.find((layer) => layer === segments[i]);
    if (hit) return hit;
  }
  return null;
}

const judgedSegments = (relative: string, spec: string): string[] => {
  const isRelative = spec === "." || spec === ".." || spec.startsWith("./") || spec.startsWith("../");
  if (!isRelative) return spec.split("/");
  const directory = posix.dirname(relative).split("/");
  const target = posix.normalize(posix.join(posix.dirname(relative), spec)).split("/");
  let shared = 0;
  while (shared < directory.length && shared < target.length && directory[shared] === target[shared]) shared++;
  return target.slice(shared);
};

const canonical = (path: string): string => {
  try {
    return normalize(realpathSync(path));
  } catch {
    return normalize(path);
  }
};

export interface Checked {
  layered: boolean;
  findings: Finding[];
}

export function checkSource(file: string, source: string, root: string): Checked {
  const relative = posix.relative(canonical(root), canonical(file));
  const language = LANGUAGES[extensionOf(file)];
  if (!language || relative.startsWith("../")) {
    return { layered: false, findings: [] };
  }
  const layer = layerOf(relative);
  if (!layer) return { layered: false, findings: [] };
  const findings: Finding[] = [];
  for (const spec of language.extract(scan(source, language))) {
    const segments = judgedSegments(relative, spec.value);
    const broken = FORBIDDEN[layer].find((target) => segments.includes(target));
    if (broken) {
      findings.push({ file, line: spec.line, import: spec.value, rule: `${layer} must not import ${broken}` });
    }
  }
  return { layered: true, findings };
}

function walk(dir: string, out: string[]): void {
  const entries = readdirSync(dir, { withFileTypes: true }).sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
  for (const entry of entries) {
    const full = posix.join(normalize(dir), entry.name);
    if (entry.isDirectory()) {
      if (SKIPPED_DIRECTORIES.has(entry.name) || entry.name.startsWith(".")) continue;
      walk(full, out);
    } else if (entry.isFile() && LANGUAGES[extensionOf(entry.name)]) {
      out.push(full);
    }
  }
}

const parseFlags = (argv: string[]): Flags => {
  const flags: Flags = {};
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === "--stage") flags.stage = argv[++i];
    else if (argv[i] === "--file-path" || argv[i] === "--output-path") flags.filePath = argv[++i];
    else if (argv[i] === "--root") flags.root = argv[++i];
  }
  return flags;
};

const fail = (message: string): void => {
  process.stderr.write(`aidlc-sensor-layering: ${message}\n`);
  process.exitCode = 1;
};

const report = (findings: Finding[], layered: number, reason?: string): void => {
  const pass = findings.length === 0 && reason === undefined;
  const result = { pass, findings_count: findings.length, layered_files: layered, ...(reason ? { reason } : {}), findings };
  process.stdout.write(`${JSON.stringify(result)}\n`);
};

export function main(argv: string[]): void {
  const flags = parseFlags(argv);
  if (flags.root !== undefined) {
    if (!existsSync(flags.root) || !statSync(flags.root).isDirectory()) {
      fail(`--root is not a directory: ${flags.root}`);
      return;
    }
    const files: string[] = [];
    walk(flags.root, files);
    const checked = files.map((file) => checkSource(file, readFileSync(file, "utf-8"), flags.root as string));
    const findings = checked.flatMap((c) => c.findings);
    const layered = checked.filter((c) => c.layered).length;
    const reason = layered === 0 ? "no layer directories (domain, application, infrastructure) were found under the root" : undefined;
    report(findings, layered, reason);
    if (findings.length > 0 || reason !== undefined) process.exitCode = 1;
    return;
  }
  if (!flags.filePath) {
    fail("--file-path is required (or --root <dir>)");
    return;
  }
  if (!existsSync(flags.filePath) || !statSync(flags.filePath).isFile()) {
    report([], 0);
    return;
  }
  const checked = checkSource(flags.filePath, readFileSync(flags.filePath, "utf-8"), process.cwd());
  report(checked.findings, checked.layered ? 1 : 0);
}

if (import.meta.main) main(process.argv.slice(2));
