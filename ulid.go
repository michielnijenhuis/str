package main

import (
	"github.com/michielnijenhuis/cli"
	"github.com/oklog/ulid/v2"
)

var UlidCmd = &cli.Command{
	Name:        "ulid",
	Description: "Generate a new ULID",
	Run: func(args []string, ctx *cli.CommandCtx) {
		ctx.IO.Writeln(ulid.Make().String())
	},
}
