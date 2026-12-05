package main

import (
	"strings"

	"github.com/michielnijenhuis/cli"
)

var BeforeCmd = &cli.Command{
	Name:        "before",
	Description: "Return the portion of a string before the first occurrence of a given value",
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string",
			Required:    true,
		},
		&cli.StringArg{
			Name:        "value",
			Description: "The value to search for in the input string",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		value := ctx.IO.String("value")

		parts := input
		if idx := strings.Index(input, value); idx != -1 {
			parts = input[:idx]
		}

		ctx.IO.Writeln(parts)
	},
}
