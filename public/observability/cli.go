package observability

import (
	"slices"

	"github.com/h423l-dev/boxer/public/observability/tracing"
	"github.com/urfave/cli/v2"
)

func NewCliCommand() *cli.Command {
	return &cli.Command{
		Name: "observability",
		Subcommands: slices.Concat(
			tracing.NewCliCommands(),
		),
	}
}
