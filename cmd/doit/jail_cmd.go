package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/obscure-toolkit/obscure/internal/jail"
)

func cmdJail(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printJailHelp(stderr)
		return 2
	}

	subcommand := args[0]
	rest := args[1:]

	switch subcommand {
	case "create":
		return jailCreate(rest, stdout, stderr)
	case "list":
		return jailList(stdout, stderr)
	case "edit":
		return jailEdit(rest, stderr)
	case "start":
		return jailStart(rest, stderr)
	case "stop":
		return jailStop(rest, stderr)
	case "exec":
		return jailExec(rest, stderr)
	case "delete":
		return jailDelete(rest, stdout, stderr)
	case "help", "-h", "--help":
		printJailHelp(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "doit jail: unknown subcommand %q\n", subcommand)
		printJailHelp(stderr)
		return 2
	}
}

func jailCreate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, "doit jail create:", err)
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "doit jail create: exactly one jail name is required")
		return 2
	}
	name := fs.Arg(0)
	cfg, err := jail.Create(jail.DefaultConfigDir, jail.DefaultRootDir, name)
	if err != nil {
		fmt.Fprintln(stderr, "doit jail create:", err)
		return 1
	}
	fmt.Fprintf(stdout, "ok: created jail %s\n", cfg.Name)
	fmt.Fprintf(stdout, "config: %s/%s.toml\n", jail.DefaultConfigDir, cfg.Name)
	fmt.Fprintf(stdout, "root: %s\n", cfg.Root)
	fmt.Fprintf(stdout, "edit it with: sudo doit jail edit %s\n", cfg.Name)
	return 0
}

func jailList(stdout, stderr io.Writer) int {
	names, err := jail.List(jail.DefaultConfigDir)
	if err != nil {
		fmt.Fprintln(stderr, "doit jail list:", err)
		return 1
	}
	if len(names) == 0 {
		fmt.Fprintln(stdout, "no jails configured")
		return 0
	}
	for _, name := range names {
		running := "stopped"
		if isRunning, err := jail.Running(name); err == nil && isRunning {
			running = "running"
		}
		fmt.Fprintf(stdout, "%s\t%s\n", name, running)
	}
	return 0
}

func jailEdit(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "doit jail edit: exactly one jail name is required")
		return 2
	}
	name := args[0]
	if !jail.Exists(jail.DefaultConfigDir, name) {
		fmt.Fprintf(stderr, "doit jail edit: jail %s does not exist\n", name)
		return 1
	}
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nano"
	}
	cmd := exec.Command(editor, jail.DefaultConfigDir+"/"+name+".toml")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(stderr, "doit jail edit:", err)
		return 1
	}
	if _, err := jail.Load(jail.DefaultConfigDir, name); err != nil {
		fmt.Fprintln(stderr, "doit jail edit: invalid jail configuration:", err)
		return 1
	}
	fmt.Fprintf(stderr, "ok: jail %s configuration is valid\n", name)
	return 0
}

func jailStart(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "doit jail start: exactly one jail name is required")
		return 2
	}
	cfg, err := jail.Load(jail.DefaultConfigDir, args[0])
	if err != nil {
		fmt.Fprintln(stderr, "doit jail start:", err)
		return 1
	}
	if err := jail.Start(cfg); err != nil {
		fmt.Fprintln(stderr, "doit jail start:", err)
		return 1
	}
	return 0
}

func jailStop(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "doit jail stop: exactly one jail name is required")
		return 2
	}
	if err := jail.Stop(args[0]); err != nil {
		fmt.Fprintln(stderr, "doit jail stop:", err)
		return 1
	}
	fmt.Fprintf(stderr, "ok: stopped jail %s\n", args[0])
	return 0
}

func jailExec(args []string, stderr io.Writer) int {
	if len(args) < 2 {
		fmt.Fprintln(stderr, "doit jail exec: usage: doit jail exec NAME COMMAND [ARGS...]")
		return 2
	}
	if err := jail.Exec(args[0], args[1:]); err != nil {
		fmt.Fprintln(stderr, "doit jail exec:", err)
		return 1
	}
	return 0
}

func jailDelete(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	yes := fs.Bool("yes", false, "do not ask for confirmation")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, "doit jail delete:", err)
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "doit jail delete: exactly one jail name is required")
		return 2
	}
	name := fs.Arg(0)
	if !jail.Exists(jail.DefaultConfigDir, name) {
		fmt.Fprintf(stderr, "doit jail delete: jail %s does not exist\n", name)
		return 1
	}
	if running, err := jail.Running(name); err == nil && running {
		fmt.Fprintf(stderr, "doit jail delete: jail %s is running; stop it first\n", name)
		return 1
	}
	if !*yes {
		fmt.Fprintf(stderr, "Delete jail %q and its filesystem at %s? [y/N] ", name, jail.DefaultRootDir+"/"+name)
		reader := bufio.NewReader(os.Stdin)
		answer, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(stderr, "doit jail delete:", err)
			return 1
		}
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			fmt.Fprintln(stderr, "cancelled")
			return 0
		}
	}
	if err := jail.Delete(jail.DefaultConfigDir, jail.DefaultRootDir, name); err != nil {
		fmt.Fprintln(stderr, "doit jail delete:", err)
		return 1
	}
	fmt.Fprintf(stdout, "ok: deleted jail %s\n", name)
	return 0
}

func printJailHelp(w io.Writer) {
	fmt.Fprint(w, `Usage:
  doit jail <subcommand> [arguments]

Manage isolated application environments using systemd-nspawn.

Subcommands:
  create NAME            create a jail definition and root directory
  list                   list configured jails and their state
  edit NAME              edit a jail configuration with $EDITOR
  start NAME             start a configured jail
  stop NAME              stop a running jail
  exec NAME COMMAND...   run a command in a running jail
  delete [--yes] NAME    delete a stopped jail and its filesystem
`)
}
