package graph

import (
	"flag"
	"os"

	"github.com/rp2709/gotopo/gotopo"
)

type command int

const (
	create command = iota
	stats
	export
)

var commandFromName = map[string]command{
	"create": create,
	"stats":  stats,
	"export": export,
}

var commandDescription = map[command]string{
	create: "Create a new path between to points",
	stats:  "Show statistics about a path or compare two",
	export: "Export a path to GPX or GeoJSON file",
}

type commandFunction func(gotopo.DatabaseConfig, []string) error

var commandEntrypoint = map[command]commandFunction{
	create: doCreate,
	stats:  doStats,
	export: doExport,
}

func Run(db gotopo.DatabaseConfig, args []string) error {
	flags := flag.NewFlagSet("path", flag.ExitOnError)
	_ = flags.Parse(args)

	// read subcommand
	if flags.NArg() < 1 {
		flags.Usage()
		os.Exit(1)
	}
	cmd, ok := commandFromName[flags.Arg(0)]
	if !ok {
		flags.Usage()
		os.Exit(2)
	}

	commandArgs := flags.Args()[1:]
	return commandEntrypoint[cmd](db, commandArgs)
}
