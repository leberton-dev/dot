package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	// "log/slog"
)

func main() {
	ctx := loadContext()
	runCommand(ctx)
}

type ProgramContext struct {
	nameCommand string
	profile     string
	config      Config
	tomlPath    string
}

func loadContext() ProgramContext {
	command, configPath, profile := checkFlags()

	tomlPath, err := expandHome(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dot: %s\n", err)
		os.Exit(1)
	}

	config, err := loadConfig(tomlPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dot: %s\n", err)
		os.Exit(1)
	}

	return ProgramContext{command, *profile, config, tomlPath}
}

func checkFlags() (string, *string, *string) {
	if len(os.Args) == 1 {
		fmt.Fprintf(os.Stderr, "usage: %s <command> [--config PATH] [--profile NAME]\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "commands: status, install")
		os.Exit(2)
	}

	command := os.Args[1]

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	configPath := flags.String("config", "~/.dotfiles/dotfiles.toml", "config path")
	profile := flags.String("profile", "ubuntu", "profile to use")

	err := flags.Parse(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %s\n", os.Args[0], err)
		fmt.Fprintln(os.Stderr, "run 'dot' without arguments to see usage")
		os.Exit(2)
	}

	return command, configPath, profile
}

func runCommand(ctx ProgramContext) {
	switch ctx.nameCommand {
	case "status":
		runStatus(ctx.profile, ctx.config, ctx.tomlPath)
	case "install":
		runInstall(ctx.profile, ctx.config, ctx.tomlPath)
	default:
		fmt.Fprintf(os.Stderr, "dot: unknown command %q\n", ctx.nameCommand)
		fmt.Fprintln(os.Stderr, "run 'dot' without arguments to see usage")
		os.Exit(2)
	}
}
