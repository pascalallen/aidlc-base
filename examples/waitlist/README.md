# Waitlist demo

A small Go HTTP service for waitlists: an operator creates a named Waitlist with a capacity, people join it with their email and read their 1-based Position, and the operator promotes the Entry at the head. Joining a full Waitlist, joining twice with one email and promoting an empty Waitlist are refused.

The AI-DLC engine built it, with the `ddd-hex` Base and the `waitlist-factory` Factory composed. The code and the full record of the run that produced it are both here.

## How it was produced

- Engine 2.12.0 (`aidlc config --pin 2.12.0`), Claude Code harness, run headless with `claude -p ... --model sonnet --permission-mode acceptEdits`. The engine's reviewer agents ran on Opus.
- Scope `waitlist-factory-service`; plugins `ddd-hex` 0.1.0 and `waitlist-factory` 0.1.0; test methodology `tdd`, recorded by hand in `aidlc/spaces/default/memory/project.md`.
- Setup, from this directory, with `<repo>` the repository root and `<out>` any scratch directory:

  ```bash
  aidlc config --pin 2.12.0
  aidlc config --harness claude --mcp none --yes
  aidlc plugin build claude <out>/ddd-hex --plugin-root <repo>/plugins/ddd-hex
  aidlc plugin build claude <out>/waitlist-factory --plugin-root <repo>/plugins/waitlist-factory
  aidlc engine plugin sync --plugin-root <out>/ddd-hex
  CLAUDE_PLUGIN_ROOT=<out>/ddd-hex aidlc engine plugin sync --plugin-root <out>/waitlist-factory
  aidlc doctor
  ```

  The Factory's sync composes only when its Base is visible as an installed plugin. Run without the `CLAUDE_PLUGIN_ROOT` line, it holds the Factory ("needs ddd-hex ^0.1.0, which is not installed"). Pointing `CLAUDE_PLUGIN_ROOT` at the Base's build directory makes it visible for that one sync. `aidlc doctor` then warns that both plugins are missing from the host's plugin list, and says that plugins composed from their folders keep working.

## The honest account

- **Who replied.** An AI agent acting for the repository owner, with his delegation, gave every reply at every question and Gate: the Intent, the answers and the decisions. No person typed them. The audit record still shows `Git Name` on each approval, because the engine writes the git identity of the machine it runs on.
- **Waiver.** The human-presence waiver (`AIDLC_SKIP_HUMAN_PRESENCE_GUARD`) was not used. The engine accepted the headless turns as they came.
- **Turns and changes.** It took 28 turns, each logged in [`RUN.md`](RUN.md) with the reply written out in full. All 9 stages were approved. Changes were requested at three Gates:
  1. Requirements (turn 4): add the Waitlist summary query, fix the order of the refusal checks, add a test criterion for concurrent joins with one email.
  2. Domain design (turn 8): a promotion replies with no data; the join time comes from a clock port after the lock; one transaction per command, with events dispatched after commit; times are UTC; a malformed identity is 404; Create raises `WaitlistCreated`.
  3. Domain design (turn 9): a join returns only the new Entry's identity; join times are strictly increasing; fixes to wording.
- **Pause.** At code generation the headless session could not run `go`, `gofmt`, `docker compose` or `bin/*`. The owner approved exactly those four command patterns for this run. From turn 26 the session was launched with them allowed.
- **Hand edits.** Two. `chmod +x bin/*`, because the session was not allowed to run `chmod`. And after review, the two published ports in `docker-compose.yml` were bound to `127.0.0.1`; as generated they were open to the local network with a committed development password. The two assertions in `cmd/waitlist/packaging_test.go` that pin those port strings were updated to match. No other line of generated Go was edited by hand.
- **Changes to the record.** In `aidlc/`, two absolute paths in the audit shard started with the home directory. That prefix was replaced with `<home>`. A third path in the shard is cut short at `/Users/` and was left as written. The audit shard was renamed from a name made from this machine's host name to `demo-9fde729c882e.md`. The engine reads every `audit/*.md`, so the record stays readable, and `aidlc doctor` reports 0 problems after the change. Nothing else in the record was changed.

- **What is not committed.** The engine's own harness files, which `aidlc config --harness claude` writes to `.claude/` (about 320,000 lines), are left out of git. The setup commands above write them again, with both plugins composed.

## What review found

An independent review ran the service against PostgreSQL: the full HTTP flow on an empty volume, 60 simultaneous joins at capacity 5 (5 accepted), 60 simultaneous joins with one email (1 accepted), and 200 joins with 10 concurrent promotions (positions without gaps, join times strictly increasing). It found no wrong behaviour. It found one deviation from the Base, left as generated:

- The in-memory adapters live in `internal/waitlist/application/inmemory/` and only tests import them. The Base says every port's adapter belongs in infrastructure, and it also says to test the domain and application layers with in-memory adapters, without saying where those live. The engine chose the application layer, the choice was accepted at a Gate, and no ADR records it. The layering Sensor checks imports, so it does not catch this. The gap is in the Base's rules and is tracked in [#17](https://github.com/pascalallen/aidlc-base/issues/17).

## Reading the record

The run's record is `aidlc/spaces/default/intents/261219-waitlist-service/`:

- `aidlc-state.md`: the plan of stages and the status of each.
- `audit/demo-9fde729c882e.md`: every event in order, including each reply and approval.
- `inception/` and `construction/`: what each stage wrote (requirements, the context map, ADRs, the domain model, the code-generation plan, the red-green log, reviews, and the build-and-test summary with its target verification matrix).

## Running it

```bash
bin/up        # PostgreSQL on host port 15432, the service on 18080; migrations run at startup
bin/down -v   # stop and remove the containers and the volume
```

Routes: `POST /waitlists`, `GET /waitlists/:id`, `POST /waitlists/:id/entries`, `GET /waitlists/:id/position?email=`, `POST /waitlists/:id/promotions`.

The gate the Factory names, run in this directory:

```bash
gofmt -l . && go vet ./... && go build ./... && go test -race -cover ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go run -mod=mod github.com/google/wire/cmd/wire diff ./...
go test -race -tags integration ./...   # needs bin/up
bun ../../plugins/ddd-hex/tools/aidlc-sensor-layering.ts --root .
```
