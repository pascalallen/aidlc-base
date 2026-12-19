---
id: layering
kind: deterministic
command: bun {{HARNESS_DIR}}/tools/aidlc-sensor-layering.ts
default_severity: advisory
description: Fails when a source file imports against the dependency direction (domain imports neither application nor infrastructure; application does not import infrastructure) (ddd-hex plugin, advisory)
category: code-quality
fire_on: write
matches: "**/{domain,application,infrastructure}/**/*.{go,ts,tsx,mts,cts,js,jsx,mjs,cjs}"
input_schema:
  file_path: string
output_schema:
  pass: boolean
  findings_count: integer
  layered_files: integer
  reason: string
  findings:
    - file: string
      line: number
      import: string
      rule: string
timeout_seconds: 30
---

# layering sensor (ddd-hex)

ADVISORY. Reads one source file, takes its layer from the nearest directory named `domain`, `application` or `infrastructure` below the project directory (a file outside it passes through), and reports every import that breaks the dependency direction: infrastructure may import application and domain, application may import domain, domain imports neither. A relative import is resolved against the file's directory and judged on the path segments beyond the directory it shares with the file. A file in no layer, or in a language it does not read, passes through.

Each finding names the file, the line, the import and the rule broken. The same tool scans a whole tree with `--root <dir>`, which the Build and Test stage runs as the layering check. It exits 1 on any finding, and also when the tree has no layer directories: the result then has `pass: false`, no findings, `layered_files: 0` and a `reason`, so a tree with nothing to check never reads as a pass. Every result carries `layered_files`, the count of files that were in a layer and were checked.

Layers are inferred from directory names and imports are judged as text. See ADR 0003 for what that gives up.

## Advisory note

A write-fired sensor is advisory in engine 2.12.0, so a `SENSOR_FAILED` here is reported, not enforced. The `--root` check in Build and Test is what fails a build.
