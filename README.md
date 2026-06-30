# Sandforge

**The fastest, fully-local inner loop of the AI SDLC** — a one-command local Git forge where
multiple AI agents iterate code → review → fix → check against *real* GitHub-Actions CI, then emit
one clean, validated PR to upstream. See [`goal.md`](goal.md) for the contract, [`design.md`](design.md)
for the architecture, [`prd.md`](prd.md) for the first deploy target, [`loop.md`](loop.md) for the build loop.

## One command

```bash
make e2e          # stand it up and run the WHOLE closed loop, validating every acceptance criterion
```

That single command (idempotent, repeatable) builds the CLI + warm CI image, brings up the control
plane, seeds a local upstream, runs **3 concurrent AI-agent simulations** against real CI, promotes
`work/* → staging → main`, spins the deploy-target stack, runs **machine-checked PRD validation**
(10 success criteria incl. Playwright UI e2e), opens **one squash PR** upstream, and prints a
per-criterion pass/fail report. Exit 0 only if every checked criterion passes.

### Latest validated run

```
 ✅ AC-1  Inner loop ≤30s            fastest agent loop 26.8s; warm loop 10.5s
 ✅ AC-2  Warm runner overhead       no cold-runner penalty
 ✅ AC-3  Review handoff             review comment in 0.4s
 ✅ AC-4  3 concurrent agents        3/3 green on isolated worktrees, no collision
 ✅ AC-5  No creds leak              runner env clean of GITHUB/GH/AWS/GITLAB/NPM tokens
 ✅ AC-6  One clean squash PR        opened on upstream with PRD report
 ✅ AC-7  PRD machine-checked        10/10 SC pass; staging-main gates green
 ✅ AC-8  e2e vs running env         deploy-target spun on demand + torn down
 ✅ AC-9  Footprint                  control plane ≈272 MiB (≤2 GB)
 RESULT: ALL CHECKED CRITERIA PASSED ✅   (total 116s)
```

## Day-to-day commands

```bash
make init                       # bring up control plane only (forge + Postgres + warm runner)
bin/sandforge import <url> [name]   # seed a writable repo from upstream; keep upstream remote
bin/sandforge status                # one-screen instance summary
bin/sandforge logs [svc] -f         # tail logs
bin/sandforge graduate <repo> main  # rebase onto upstream, spin deploy-target, run e2e + PRD validation
make down                       # tear down
make reset                      # wipe instance state + rotate credentials
```

Agents never call the CLI — they just `git` against the fixed clone URL `http://127.0.0.1:3000`.

## Architecture (two compose stacks — never conflated)

| Stack | Lifetime | Contents |
|-------|----------|----------|
| **Control plane** | warm | Caddy LB · Forgejo · Postgres · `act_runner` (host Docker, no DinD) |
| **Deploy target** | on-demand at `graduate` | Caddy LB · React/TS frontend + Go backend · Postgres |

```
agents ──git──> 127.0.0.1:3000 (LB) ──> Forgejo ──webhook──> act_runner ──host docker──> CI jobs
                                              │                                  └──> deploy-target (e2e)
                                              └══ graduate/upstream ══> upstream PR (only prod-touching step)
```

## Layout

```
cmd/sandforge        # CLI entrypoint
internal/{config,logx,compose,forge,prd,loop,app}   # thin orchestration over docker/git/Forgejo API
deploy/control-plane # control-plane.compose.yml (pinned versions)
deploy/ci-image      # warm CI job image: Go+Node, fixes Docker 29 /var/run extraction
deploy/tasks-app     # the deploy-target reference app + verify.sh (SC runner)
.logs/{decisions,events}  # JSONL decision + event logs
```

## Configuration

Embedded defaults are sensible; override via `sandforge.yaml` or `SANDFORGE_*` env (project name,
HTTP port, image versions, CI image, ephemeral mode). Most users never touch it.

## Requirements

Docker (with Compose v2) running, Go 1.25+, Node (for the deploy target's frontend build). Tested
on Docker 29 / Linux.

## Notes

- **Local upstream by default** for the self-test (repeatable/idempotent). Point `upstream` at real
  GitHub via `gh` to ship for real.
- **AC-1 "faster than GitHub incl. queue wait"** is a manual benchmark (can't be measured
  hermetically); the automated loop asserts the absolute ≤30s contract.
- **Docker 29 gotcha** (handled): standard `act` images symlink `/var/run → /run`, which Docker 29's
  hardened tar-extraction rejects, silently hanging every CI job. `deploy/ci-image` de-symlinks it.
