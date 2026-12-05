package main

import (
	"os"

	"github.com/michielnijenhuis/cli"
	"github.com/oklog/ulid/v2"
)

var IsUlidCmd = &cli.Command{
	Name:        "is-ulid",
	Description: "Check if the input string is a valid ULID",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:        "output",
			Shortcuts:   []string{"o"},
			Description: "Output the result of the ULID check as `true` or `false`",
		},
	},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "Input string to check for Ulid validity",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		output := ctx.IO.Bool("output")

		if _, err := ulid.Parse(input); err != nil {
			if output {
				ctx.IO.Writeln("false")
			}

			os.Exit(1)
		}

		if output {
			ctx.IO.Writeln("true")
		}
	},
}
