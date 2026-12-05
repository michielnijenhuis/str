package main

import (
	"encoding/json"
	"os"

	"github.com/michielnijenhuis/cli"
)

var IsJsonCmd = &cli.Command{
	Name:        "is-json",
	Description: "Check if the input string is valid JSON",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:        "output",
			Shortcuts:   []string{"o"},
			Description: "Output the result of the JSON check as `true` or `false`",
		},
	},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string to check for valid JSON",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		output := ctx.IO.Bool("output")

		if !json.Valid([]byte(input)) {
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
