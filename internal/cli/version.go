package cli

import (
	"flag"
	"fmt"

	"github.com/vwall/kitout/internal/buildinfo"
)

func (app application) runVersion(args []string, opts globalOptions) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	addGlobalFlags(fs, &opts)

	if code, done := app.parseFlags(fs, args); done {
		return code
	}

	info := buildinfo.Current()
	fmt.Fprintf(app.stdout, "kitout %s\ncommit %s\nbuilt %s\n", info.Version, info.Commit, info.BuildDate)
	return exitOK
}
