import { describe, expect, it } from "bun:test";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const tool = join(import.meta.dir, "..", "tools", "aidlc-sensor-layering.ts");
const fixtures = join(import.meta.dir, "fixtures");

interface Finding {
  file: string;
  line: number;
  import: string;
  rule: string;
}

interface Run {
  status: number | null;
  stdout: string;
  stderr: string;
  result: { pass: boolean; findings_count: number; layered_files: number; reason?: string; findings: Finding[] };
}

function runIn(cwd: string, ...args: string[]): Run {
  const spawned = spawnSync(process.execPath, [tool, ...args], { encoding: "utf-8", cwd });
  const stdout = spawned.stdout ?? "";
  let result: Run["result"] = { pass: false, findings_count: -1, layered_files: -1, findings: [] };
  const line = stdout.trim();
  if (line) result = JSON.parse(line);
  return { status: spawned.status, stdout, stderr: spawned.stderr ?? "", result };
}

const run = (...args: string[]): Run => runIn(fixtures, ...args);

const check = (relative: string): Run => run("--stage", "code-generation", "--file-path", join(fixtures, relative));

const lines = (r: Run): number[] => r.result.findings.map((f) => f.line);
const imports = (r: Run): string[] => r.result.findings.map((f) => f.import);

describe("layering sensor on one file", () => {
  it("passes a domain file that imports only its own layer", () => {
    for (const file of ["clean/domain/order.go", "clean/domain/order.ts"]) {
      const r = check(file);
      expect(r.status).toBe(0);
      expect(r.result.pass).toBe(true);
      expect(r.result.findings_count).toBe(0);
    }
  });

  it("fails a domain file that imports application and names the line", () => {
    const r = check("violations/domain/imports_application.go");
    expect(r.status).toBe(0);
    expect(r.result.pass).toBe(false);
    expect(r.result.findings_count).toBe(1);
    const [finding] = r.result.findings;
    expect(finding.line).toBe(6);
    expect(finding.import).toBe("example.com/shop/internal/application/place");
    expect(finding.file).toContain("imports_application.go");
    expect(finding.rule).toBe("domain must not import application");
  });

  it("fails a domain file that imports infrastructure", () => {
    const r = check("violations/domain/imports_infrastructure.ts");
    expect(r.result.pass).toBe(false);
    expect(r.result.findings_count).toBe(1);
    expect(r.result.findings[0].line).toBe(2);
    expect(r.result.findings[0].rule).toBe("domain must not import infrastructure");
  });

  it("passes an application file that imports domain", () => {
    const r = check("violations/application/imports_domain.ts");
    expect(r.result.pass).toBe(true);
    expect(r.result.findings_count).toBe(0);
  });

  it("fails an application file that imports infrastructure", () => {
    const r = check("violations/application/imports_infrastructure.go");
    expect(r.result.pass).toBe(false);
    expect(r.result.findings[0].rule).toBe("application must not import infrastructure");
    expect(r.result.findings[0].line).toBe(3);
  });

  it("passes an infrastructure file that imports application and domain", () => {
    for (const file of ["clean/infrastructure/store.go", "clean/infrastructure/store.ts"]) {
      const r = check(file);
      expect(r.result.pass).toBe(true);
      expect(r.result.findings_count).toBe(0);
    }
  });

  it("catches a relative import that climbs into another layer", () => {
    const r = check("violations/domain/climb.ts");
    expect(r.result.pass).toBe(false);
    expect(imports(r)).toEqual(["../../infrastructure/db"]);
  });

  it("ignores an import that only appears in a comment or a string", () => {
    for (const file of ["clean/domain/comment.go", "clean/domain/comment.ts"]) {
      const r = check(file);
      expect(r.result.pass).toBe(true);
      expect(r.result.findings_count).toBe(0);
    }
  });

  it("reads grouped, aliased, blank and dot Go imports", () => {
    const r = check("violations/domain/forms.go");
    expect(r.result.pass).toBe(false);
    expect(lines(r)).toEqual([4, 5, 6]);
    expect(imports(r)).toEqual([
      "example.com/shop/internal/application/dot",
      "example.com/shop/internal/application/place",
      "example.com/shop/internal/infrastructure/driver",
    ]);
  });

  it("reads bare import, export from, require, dynamic import and type import in TypeScript", () => {
    const r = check("violations/domain/forms.ts");
    expect(r.result.pass).toBe(false);
    expect(lines(r)).toEqual([1, 2, 3, 4, 5, 6]);
    expect(imports(r)).toEqual([
      "../infrastructure/polyfill",
      "../application/place",
      "../infrastructure/db",
      "../infrastructure/a",
      "../application/b",
      "../infrastructure/c",
    ]);
  });

  it("reads a single aliased Go import", () => {
    const r = check("violations/domain/single_alias.go");
    expect(r.result.pass).toBe(false);
    expect(lines(r)).toEqual([3]);
  });

  it("resolves a relative import before judging it", () => {
    const r = check("resolution/domain/detour.ts");
    expect(r.result.pass).toBe(true);
    expect(r.result.findings_count).toBe(0);
  });

  it("judges a file by the nearest layer directory", () => {
    const r = check("nested/infrastructure/domain/inner.ts");
    expect(r.result.pass).toBe(false);
    expect(r.result.findings[0].rule).toBe("domain must not import application");
  });

  it("passes through an unsupported extension inside a layer", () => {
    const r = check("clean/domain/notes.txt");
    expect(r.status).toBe(0);
    expect(r.result.pass).toBe(true);
    expect(r.result.findings_count).toBe(0);
  });

  it("does not read the directories above the root as layers", () => {
    const dir = mkdtempSync(join(tmpdir(), "layering-"));
    try {
      const project = join(dir, "application", "shop");
      mkdirSync(join(project, "src", "domain"), { recursive: true });
      const file = join(project, "src", "domain", "order.ts");
      writeFileSync(file, 'import { Money } from "./money";\nimport { Sku } from "../domain/sku";\n');
      const r = runIn(project, "--file-path", file);
      expect(r.result.pass).toBe(true);
      expect(r.result.findings_count).toBe(0);
      expect(r.result.layered_files).toBe(1);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it("passes through a file outside the root", () => {
    const dir = mkdtempSync(join(tmpdir(), "layering-"));
    try {
      mkdirSync(join(dir, "domain"), { recursive: true });
      const file = join(dir, "domain", "bad.ts");
      writeFileSync(file, 'import { Db } from "../infrastructure/db";\n');
      const r = runIn(fixtures, "--file-path", file);
      expect(r.result.pass).toBe(true);
      expect(r.result.layered_files).toBe(0);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it("resolves a relative import that climbs and returns before judging it", () => {
    const r = check("resolution/domain/sub/detour_up.ts");
    expect(r.result.pass).toBe(true);
  });

  it("counts lines across a block comment", () => {
    expect(lines(check("violations/domain/blockline.ts"))).toEqual([3]);
  });

  it("counts lines across a multi-line template", () => {
    expect(lines(check("violations/domain/multiline.ts"))).toEqual([3]);
  });

  it("keeps reading a template placeholder that holds braces", () => {
    expect(lines(check("violations/domain/nestedbraces.ts"))).toEqual([1]);
    expect(lines(check("violations/domain/bracesafter.ts"))).toEqual([1]);
  });

  it("treats a Go raw string as having no escapes and no placeholders", () => {
    const r = check("violations/domain/rawstrings.go");
    expect(lines(r)).toEqual([6]);
  });

  it("does not judge a sibling import by the layer directories around the file", () => {
    const r = check("nested/infrastructure/domain/sibling.ts");
    expect(r.result.pass).toBe(true);
    expect(r.result.findings_count).toBe(0);
  });

  it("judges a relative import by the nearest layer of its target when layers nest", () => {
    const up = check("nested/infrastructure/domain/up.ts");
    expect(up.result.pass).toBe(false);
    expect(up.result.findings[0].rule).toBe("domain must not import infrastructure");
    const mirror = check("nested/application/domain/x.ts");
    expect(mirror.result.pass).toBe(false);
    expect(mirror.result.findings[0].rule).toBe("domain must not import application");
  });

  it("judges a bare parent import by the directory it names", () => {
    const r = check("nested/infrastructure/domain/parent.ts");
    expect(r.result.pass).toBe(false);
    expect(r.result.findings[0].rule).toBe("domain must not import infrastructure");
  });

  it("judges a relative import of a layer directory itself", () => {
    const r = check("nested/application/domain/dir.ts");
    expect(r.result.pass).toBe(false);
    expect(r.result.findings[0].rule).toBe("domain must not import infrastructure");
  });

  it("catches a climb into another context's infrastructure", () => {
    const r = check("contexts/orders/domain/cross.ts");
    expect(r.result.pass).toBe(false);
    expect(imports(r)).toEqual(["../../billing/infrastructure/db"]);
  });

  it("is not fooled by an escaped quote before an import on the same line", () => {
    const r = check("violations/domain/escape.ts");
    expect(lines(r)).toEqual([1]);
  });

  it("is not swallowed by an unterminated apostrophe in JSX text", () => {
    const r = check("violations/domain/apostrophe.tsx");
    expect(lines(r)).toEqual([2]);
  });

  it("counts the line after a string continued with a backslash", () => {
    const r = check("violations/domain/continuation.ts");
    expect(lines(r)).toEqual([3]);
  });

  it("reads imports inside a template placeholder and ignores import text in template text", () => {
    const r = check("violations/domain/template.ts");
    expect(lines(r)).toEqual([1, 2]);
    expect(imports(r)).toEqual(["../infrastructure/db", "../application/x"]);
  });

  it("reports how many layered files it checked", () => {
    expect(check("clean/domain/order.go").result.layered_files).toBe(1);
  });

  it("passes through a file outside any layer", () => {
    const r = check("clean/other/util.go");
    expect(r.status).toBe(0);
    expect(r.result.pass).toBe(true);
    expect(r.result.findings_count).toBe(0);
  });

  it("passes through an unsupported extension", () => {
    const r = check("clean/other/notes.txt");
    expect(r.status).toBe(0);
    expect(r.result.pass).toBe(true);
    expect(r.result.findings_count).toBe(0);
  });

  it("passes through a file that does not exist", () => {
    const r = check("clean/domain/missing.go");
    expect(r.status).toBe(0);
    expect(r.result.pass).toBe(true);
  });

  it("accepts --output-path as the path flag", () => {
    const r = run("--stage", "code-generation", "--output-path", join(fixtures, "violations/domain/climb.ts"));
    expect(r.status).toBe(0);
    expect(r.result.pass).toBe(false);
    expect(r.result.findings_count).toBe(1);
  });
});

describe("layering sensor over a root", () => {
  it("exits 0 over a clean tree and skips vendor and hidden directories", () => {
    const r = run("--root", join(fixtures, "clean"));
    expect(r.status).toBe(0);
    expect(r.result.pass).toBe(true);
    expect(r.result.findings_count).toBe(0);
  });

  it("counts the layered files it checked in a clean tree", () => {
    expect(run("--root", join(fixtures, "clean")).result.layered_files).toBe(8);
  });

  it("does not report a tree with no layer directories as a pass", () => {
    const r = run("--root", join(fixtures, "unlayered"));
    expect(r.status).toBe(1);
    expect(r.result.pass).toBe(false);
    expect(r.result.findings_count).toBe(0);
    expect(r.result.layered_files).toBe(0);
    expect(r.result.reason).toContain("no layer directories");
  });

  it("skips node_modules", () => {
    const dir = mkdtempSync(join(tmpdir(), "layering-"));
    try {
      mkdirSync(join(dir, "domain"), { recursive: true });
      writeFileSync(join(dir, "domain", "ok.ts"), "export const ok = 1;\n");
      mkdirSync(join(dir, "node_modules", "domain"), { recursive: true });
      writeFileSync(join(dir, "node_modules", "domain", "bad.ts"), 'import { Db } from "../infrastructure/db";\n');
      const r = run("--root", dir);
      expect(r.status).toBe(0);
      expect(r.result.findings_count).toBe(0);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it("exits 1 over a tree with one planted violation and reports exactly that finding", () => {
    const r = run("--root", join(fixtures, "one-violation"));
    expect(r.status).toBe(1);
    expect(r.result.pass).toBe(false);
    expect(r.result.findings_count).toBe(1);
    expect(r.result.findings).toHaveLength(1);
    expect(r.result.findings[0].file).toContain("one-violation/domain/bad.go");
    expect(r.result.findings[0].line).toBe(3);
    expect(r.result.findings[0].import).toBe("example.com/shop/internal/infrastructure/db");
  });

  it("reports every finding across files in a stable order", () => {
    const r = run("--root", join(fixtures, "violations"));
    expect(r.status).toBe(1);
    expect(r.result.findings_count).toBe(r.result.findings.length);
    expect(r.result.findings_count).toBe(1 + 1 + 1 + 3 + 6 + 1 + 1 + 1 + 1 + 1 + 2 + 1 + 1 + 1 + 1 + 1);
    const files = r.result.findings.map((f) => f.file);
    expect(files).toEqual([...files].sort());
  });

  it("fails when the root is not a directory", () => {
    const r = run("--root", join(fixtures, "does-not-exist"));
    expect(r.status).toBe(1);
    expect(r.stdout.trim()).toBe("");
    expect(r.stderr).toContain("--root is not a directory");
  });
});

describe("layering sensor argv contract", () => {
  it("exits 1 with a message on stderr when no path flag is given", () => {
    const r = run("--stage", "code-generation");
    expect(r.status).toBe(1);
    expect(r.stdout.trim()).toBe("");
    expect(r.stderr).toContain("--file-path");
  });

  it("does not run when imported and parses the argv it is given", () => {
    const probe = `import { main } from ${JSON.stringify(tool)}; main(["--file-path", ${JSON.stringify(join(fixtures, "violations/domain/climb.ts"))}]);`;
    const spawned = spawnSync(process.execPath, ["-e", probe, "ignored", "--root", "nowhere"], { encoding: "utf-8", cwd: fixtures });
    expect(spawned.status).toBe(0);
    const result = JSON.parse(spawned.stdout.trim());
    expect(result.pass).toBe(false);
    expect(result.findings_count).toBe(1);
  });

  it("prints exactly one JSON line", () => {
    const r = run("--file-path", join(fixtures, "violations/domain/forms.ts"));
    expect(r.stdout.trim().split("\n")).toHaveLength(1);
  });
});

interface Deviation {
  file: string;
  line: number;
  import: string;
  rule: string;
  adr?: string;
}

interface DeviationResult {
  pass: boolean;
  findings_count: number;
  allowed_count: number;
  layered_files: number;
  reason?: string;
  findings: Deviation[];
  allowed: Deviation[];
  unused?: Array<{ from: string; import: string; adr: string; reason: string }>;
}

const inFixture = (name: string, ...args: string[]): { status: number | null; result: DeviationResult } => {
  const r = runIn(join(fixtures, name), ...args);
  return { status: r.status, result: r.result as unknown as DeviationResult };
};

const scan = (name: string) => inFixture(name, "--root", ".");
const sensor = (name: string, file: string) => inFixture(name, "--stage", "code-generation", "--file-path", join(fixtures, name, file));

const messaging = "example.com/m/internal/app/infrastructure/messaging";

describe("recorded layer deviations over a root", () => {
  it("allows a listed import from a matching file and passes the run", () => {
    const { status, result } = scan("deviations-ok");
    expect(status).toBe(0);
    expect(result.pass).toBe(true);
    expect(result.findings_count).toBe(0);
    expect(result.allowed_count).toBe(2);
    expect(result.allowed.map((a) => a.import).sort()).toEqual([messaging, `${messaging}/bus`]);
    expect(result.allowed[0].adr).toBe("docs/adr/0002-buses.md");
    expect(result.allowed[0].rule).toBe("application must not import infrastructure");
    expect(result.unused).toEqual([]);
  });

  it("still fails the same import from a file outside the entry's from glob", () => {
    const { status, result } = scan("deviations-scope");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    expect(result.findings.map((f) => f.file).some((f) => f.includes("internal/other/application/place.go"))).toBe(true);
    expect(result.allowed.map((f) => f.file).every((f) => f.includes("internal/app/application/place.go"))).toBe(true);
  });

  it("still fails an import that only shares a prefix without a segment boundary", () => {
    const { result } = scan("deviations-scope");
    expect(result.findings.map((f) => f.import)).toContain(`${messaging}x`);
    expect(result.allowed.map((f) => f.import)).not.toContain(`${messaging}x`);
    expect(result.findings_count).toBe(2);
    expect(result.allowed_count).toBe(1);
  });

  it("lets a test-file glob allow the import in x_test.go but not in x.go", () => {
    const { status, result } = scan("deviations-glob");
    expect(status).toBe(1);
    expect(result.allowed.map((f) => f.file)).toHaveLength(1);
    expect(result.allowed[0].file).toContain("place_test.go");
    expect(result.findings).toHaveLength(1);
    expect(result.findings[0].file).toMatch(/place\.go$/);
  });

  it("matches a relative import by its resolved project-relative path on a segment boundary", () => {
    const { result } = scan("deviations-relative");
    expect(result.allowed.map((f) => f.file)).toHaveLength(1);
    expect(result.allowed[0].file).toContain("place.ts");
    expect(result.findings.map((f) => f.file)).toHaveLength(1);
    expect(result.findings[0].file).toContain("near.ts");
  });

  it("fails an entry whose ADR file is missing and names the allow file", () => {
    const { status, result } = scan("deviations-no-adr");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    const own = result.findings.find((f) => f.rule === "deviation cites a missing ADR");
    expect(own).toBeDefined();
    expect(own?.file).toContain("ddd-hex-layering-allow.json");
    expect(own?.import).toBe(messaging);
    expect(result.allowed_count).toBe(0);
    expect(result.findings.some((f) => f.file.includes("place.go"))).toBe(true);
  });

  it("fails an entry missing reason with a reason", () => {
    const { status, result } = scan("deviations-no-reason");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    expect(result.reason).toContain("ddd-hex-layering-allow.json");
    expect(result.reason).toContain("reason");
    expect(result.allowed_count).toBe(0);
  });

  it("fails an entry whose reason is blank", () => {
    const { status, result } = scan("deviations-blank-reason");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    expect(result.reason).toContain("reason");
  });

  it("fails an allow file that is not valid JSON with a reason", () => {
    const { status, result } = scan("deviations-bad-json");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    expect(result.reason).toContain("ddd-hex-layering-allow.json");
    expect(result.reason).toContain("JSON");
  });

  it("fails an allow file with an unknown top-level key", () => {
    const { status, result } = scan("deviations-unknown-key");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    expect(result.reason).toContain("allow");
  });

  it("fails a run with an unused entry and lists it in unused", () => {
    const { status, result } = scan("deviations-unused");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    expect(result.findings_count).toBe(0);
    expect(result.allowed_count).toBe(1);
    expect(result.unused).toHaveLength(1);
    expect(result.unused?.[0].import).toBe("example.com/m/internal/app/infrastructure/store");
  });

  it("judges an entry unused only inside the root being scanned", () => {
    for (const root of ["a", "b"]) {
      const { status, result } = inFixture("deviations-roots", "--root", root);
      expect(status).toBe(0);
      expect(result.pass).toBe(true);
      expect(result.unused).toEqual([]);
      expect(result.allowed_count).toBe(1);
    }
  });

  it("still fails a stale entry that lies inside the scanned root", () => {
    const a = inFixture("deviations-roots-stale", "--root", "a");
    expect(a.status).toBe(1);
    expect(a.result.unused).toHaveLength(1);
    expect(a.result.unused?.[0].import).toBe("example.com/m/internal/app/infrastructure/store");
    const b = inFixture("deviations-roots-stale", "--root", "b");
    expect(b.status).toBe(0);
    expect(b.result.unused).toEqual([]);
  });

  it("does not accept an ADR path that escapes the project directory", () => {
    const { status, result } = scan("deviations-adr-escape");
    expect(status).toBe(1);
    expect(result.findings.some((f) => f.rule === "deviation cites a missing ADR")).toBe(true);
    expect(result.allowed_count).toBe(0);
  });

  it("does not accept an ADR path that is a directory", () => {
    const { status, result } = scan("deviations-adr-dir");
    expect(status).toBe(1);
    expect(result.findings.some((f) => f.rule === "deviation cites a missing ADR")).toBe(true);
    expect(result.allowed_count).toBe(0);
  });

  it("fails an entry with an unknown key and names the key", () => {
    const { status, result } = scan("deviations-entry-key");
    expect(status).toBe(1);
    expect(result.pass).toBe(false);
    expect(result.reason).toContain("note");
  });

  it("does not let an entry allow a file in a scan root outside the working directory", () => {
    const { status, result } = inFixture("deviations-outside", "--root", "../deviations-scope");
    expect(status).toBe(1);
    expect(result.allowed_count).toBe(0);
    expect(result.findings_count).toBeGreaterThan(0);
    expect(result.unused).toEqual([]);
  });

  it("judges an entry that covers the scanned root from above as unused when it never matches", () => {
    const { status, result } = inFixture("deviations-scope-ancestor", "--root", "internal/app");
    expect(status).toBe(1);
    expect(result.unused).toHaveLength(1);
  });

  it("does not judge an entry whose literal prefix only shares leading characters with the scanned root", () => {
    const { status, result } = inFixture("deviations-scope-sibling", "--root", "internal/app");
    expect(status).toBe(0);
    expect(result.unused).toEqual([]);
  });

  it("changes nothing when there is no allow file", () => {
    const withFile = scan("deviations-scope").result;
    const r = run("--root", "violations");
    expect(r.status).toBe(1);
    expect(r.result.findings_count).toBeGreaterThan(0);
    const raw = r.result as unknown as DeviationResult;
    expect(raw.allowed_count).toBe(0);
    expect(raw.allowed).toEqual([]);
    expect("unused" in raw).toBe(false);
    expect(withFile.findings_count).toBeGreaterThan(0);
    const clean = run("--root", "clean");
    expect(clean.status).toBe(0);
    expect(clean.result.pass).toBe(true);
    expect("unused" in clean.result).toBe(false);
  });
});

describe("recorded layer deviations on one file", () => {
  it("honours the allow file for an allowed import", () => {
    const { status, result } = sensor("deviations-ok", "internal/app/application/place.go");
    expect(status).toBe(0);
    expect(result.pass).toBe(true);
    expect(result.findings_count).toBe(0);
    expect(result.allowed_count).toBe(1);
  });

  it("still fails an import outside the entry", () => {
    const { status, result } = sensor("deviations-scope", "internal/other/application/place.go");
    expect(status).toBe(0);
    expect(result.pass).toBe(false);
    expect(result.findings_count).toBe(1);
    expect(result.allowed_count).toBe(0);
  });

  it("does not report unused entries", () => {
    const { result } = sensor("deviations-unused", "internal/app/application/place.go");
    expect(result.pass).toBe(true);
    expect("unused" in result).toBe(false);
  });

  it("reports a malformed allow file as a failing result and not as a crash", () => {
    const { status, result } = sensor("deviations-bad-json", "internal/app/application/place.go");
    expect(status).toBe(0);
    expect(result.pass).toBe(false);
    expect(result.reason).toContain("ddd-hex-layering-allow.json");
  });
});
