// talplate generates Talos machine configs with talosctl from an inventory and
// patch templates.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/zystem/talplate/internal/talplate"
)

// version and commit are set at build time with
// -ldflags "-X main.version=... -X main.commit=...". A build that was not made for a
// release says "(devel)" and "unknown".
var (
	version = ""
	commit  = "unknown"
)

const usage = `Usage: talplate <command> [flags]

Commands:
  gen        write the machine config of every node and the talosconfig
  gensecret  create the secrets bundle
  apply      print the talosctl commands that apply the configs (runs nothing)
  upgrade    print the talosctl commands that upgrade the nodes (runs nothing)
  version    print the version

"talplate <command> -h" lists the flags of a command.
`

func main() {
	// Every way a run is ended must pass through the deferred removal of the
	// temporary directory, which holds decrypted secrets: also a closed terminal
	// (SIGHUP). SIGPIPE is ignored so that a closed pipe is a write error and
	// does not kill the process.
	signal.Ignore(syscall.SIGPIPE)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run returns the exit code: 0 done, 1 failed, 2 wrong use.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	command, args := args[0], args[1:]
	switch command {
	case "help", "-h", "-help", "--help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	case "version", "-version", "--version":
		_, _ = fmt.Fprintln(stdout, versionLine())
		return 0
	case "gen", "gensecret", "apply", "upgrade":
	default:
		_, _ = fmt.Fprintf(stderr, "talplate: unknown command %q\n%s", command, usage)
		return 2
	}

	fs := flag.NewFlagSet("talplate "+command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	config := fs.String("c", "talplate.yaml", "inventory `file`")
	var from string
	var apply talplate.ApplyOptions
	switch command {
	case "gen":
		fs.StringVar(&apply.OutDir, "o", "", "output `directory` (default: outDir of the inventory, or clusterconfig next to it)")
	case "gensecret":
		fs.StringVar(&from, "from", "", "take the secrets from this control plane machine config `file`")
	case "apply":
		fs.StringVar(&apply.OutDir, "o", "", "output `directory` of gen (default: as for gen)")
		fs.BoolVar(&apply.Insecure, "insecure", false, "for nodes in maintenance mode")
		fs.BoolVar(&apply.DryRun, "dry-run", false, "add --dry-run to the commands")
	case "upgrade":
		fs.StringVar(&apply.OutDir, "o", "", "output `directory` of gen (default: as for gen)")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if command == "apply" || command == "upgrade" {
		apply.Nodes = fs.Args()
	} else if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "talplate %s: unexpected argument %q\n", command, fs.Arg(0))
		return 2
	}

	inv, err := talplate.Load(ctx, *config)
	if err == nil {
		switch command {
		case "gen":
			err = talplate.Generate(ctx, inv, apply.OutDir, stdout)
		case "gensecret":
			err = talplate.GenSecret(ctx, inv, from, stdout)
		case "apply":
			err = talplate.ApplyCommands(inv, apply, stdout)
		case "upgrade":
			// Messages about a download go to stderr: stdout holds commands only.
			err = talplate.UpgradeCommands(ctx, inv, talplate.UpgradeOptions{OutDir: apply.OutDir, Nodes: apply.Nodes}, stdout, stderr)
		}
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "talplate: %v\n", err)
		return 1
	}
	return 0
}

// versionLine is what "talplate version" prints: the version and the commit.
func versionLine() string {
	return "talplate " + buildVersion() + " (commit " + commit + ")"
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
