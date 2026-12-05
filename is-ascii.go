package main

import (
	"os"
	"unicode"

	"github.com/michielnijenhuis/cli"
)

var IsAsciiCmd = &cli.Command{
	Name:        "is-ascii",
	Description: "Check if the input string contains only ASCII characters",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:        "output",
			Shortcuts:   []string{"o"},
			Description: "Output the result of the ASCII check as `true` or `false`",
		},
	},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string to check for ASCII characters",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		output := ctx.IO.Bool("output")
		n := len(input)

		for i := 0; i < n; i++ {
			if input[i] > unicode.MaxASCII {
				if output {
					ctx.IO.Writeln("false")
				}

				os.Exit(1)
			}
		}

		if output {
			ctx.IO.Writeln("true")
		}
	},
}
