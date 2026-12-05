package main

import (
	"strings"

	"github.com/michielnijenhuis/cli"
)

var BetweenCmd = &cli.Command{
	Name:        "between",
	Description: "Return the portion of a string between two given values",
	Flags:       []cli.Flag{},
	Arguments: []cli.Arg{
		&cli.StringArg{
			Name:        "input",
			Description: "The input string",
			Required:    true,
		},
		&cli.StringArg{
			Name:        "from",
			Description: "The left boundary string",
			Required:    true,
		},
		&cli.StringArg{
			Name:        "to",
			Description: "The right boundary string",
			Required:    true,
		},
	},
	Run: func(args []string, ctx *cli.CommandCtx) {
		input := ctx.IO.String("input")
		from := ctx.IO.String("from")
		to := ctx.IO.String("to")

		parts := ""
		if idxFrom := strings.Index(input, from); idxFrom != -1 {
			if idxTo := strings.Index(input[idxFrom+len(from):], to); idxTo != -1 {
				parts = input[idxFrom+len(from) : idxFrom+len(from)+idxTo]
			}
		}

		ctx.IO.Writeln(parts)
	},
}
