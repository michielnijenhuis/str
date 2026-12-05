package main

import (
	"strings"

	"github.com/michielnijenhuis/cli"
)

var AfterCmd = &cli.Command{
	Name:        "after",
	Description: "Return the remainder of a string after the first occurrence of a given value",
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
			parts = input[idx+len(value):]
		}

		ctx.IO.Writeln(parts)
	},
}
