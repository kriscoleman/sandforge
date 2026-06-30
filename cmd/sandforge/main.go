// Command sandforge is the developer's control plane for the inner-loop SDLC forge (goal.md).
// Agents never call this — they just `git` against the forge. The CLI is the human's surface.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"sandforge/internal/app"
)

const usage = `sandforge — one-command local inner-loop SDLC forge

USAGE:
  sandforge <command> [args]

COMMANDS:
  init                       Bring up the control plane (forge + Postgres + warm runner). Idempotent.
  import <url> [name]        Seed a writable repo from upstream; keep upstream as a remote.
  status                     One-screen instance summary.
  logs [service] [-f]        Tail control-plane (or a service's) logs.
  graduate <repo> <branch>   Rebase onto upstream, spin deploy-target, run e2e + PRD validation.
  upstream <repo>            Push graduated branch + open the upstream PR (only prod-touching cmd).
  e2e [--no-playwright]      Stand it up and run the WHOLE closed loop, validating every AC.
  reset                      Wipe instance state + rotate credentials.
  down [--keep]              Tear down the control plane (optionally keep volumes).

Defaults are embedded and sensible (goal.md); override via sandforge.yaml or SANDFORGE_* env.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	a, err := app.New(false)
	if err != nil {
		die(err)
	}

	switch cmd {
	case "init":
		die(a.Init())
	case "import":
		if len(args) < 1 {
			die(fmt.Errorf("usage: sandforge import <url> [name]"))
		}
		name := ""
		if len(args) >= 2 {
			name = args[1]
		}
		die(a.Import(args[0], name))
	case "status":
		die(a.Status())
	case "logs":
		fs := flag.NewFlagSet("logs", flag.ExitOnError)
		follow := fs.Bool("f", false, "follow")
		fs.Parse(args)
		svc := ""
		if fs.NArg() > 0 {
			svc = fs.Arg(0)
		}
		die(a.Logs(svc, *follow))
	case "graduate":
		if len(args) < 2 {
			die(fmt.Errorf("usage: sandforge graduate <repo> <branch>"))
		}
		prdPath := filepath.Join(a.Cfg.RepoRoot, "prd.md")
		gr, err := a.Graduate(args[0], args[1], prdPath, nil)
		if err != nil {
			die(err)
		}
		fmt.Print(gr.PRBody)
		if !gr.Report.Passed() {
			os.Exit(1)
		}
	case "upstream":
		die(fmt.Errorf("run `sandforge graduate` then `upstream` in one session, or use `sandforge e2e`; standalone upstream needs a prior graduate artifact"))
	case "e2e":
		fs := flag.NewFlagSet("e2e", flag.ExitOnError)
		noPW := fs.Bool("no-playwright", false, "skip Playwright UI criteria (SC-6/SC-7)")
		fs.Parse(args)
		ok, err := a.E2E(!*noPW)
		if err != nil {
			die(err)
		}
		if !ok {
			os.Exit(1)
		}
	case "reset":
		die(a.Reset())
	case "down":
		fs := flag.NewFlagSet("down", flag.ExitOnError)
		keep := fs.Bool("keep", false, "keep volumes")
		fs.Parse(args)
		die(a.Down(*keep))
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Printf("unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
}

func die(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
