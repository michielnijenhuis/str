package main

import (
	"log"

	"github.com/michielnijenhuis/cli"
)

var Version = "1.0.1"

var RootCmd = &cli.Command{
	Name:        "str",
	Description: "String helpers",
	Version:     Version,
	AutoExit:    true,
}

func init() {
	subCommands := []*cli.Command{
		BcryptCmd,
		CamelCmd,
		CapitalizeCmd,
		CharAtCmd,
		ContainsCmd,
		EndsWithCmd,
		FromBase64Cmd,
		IsUUIDCmd,
		JoinCmd,
		JsonDecodeCmd,
		KebabCmd,
		LenCmd,
		LowerCmd,
		NumbersCmd,
		PadEndCmd,
		PadStartCmd,
		PascalCmd,
		PasswordCmd,
		RandomCmd,
		RepeatCmd,
		ReplaceCmd,
		ReverseCmd,
		SliceCmd,
		SnakeCmd,
		SquishCmd,
		StartsWithCmd,
		SubstrCountCmd,
		ToBase64Cmd,
		TrimCmd,
		TruncateCmd,
		UUIDCmd,
		UpperCmd,
		WordCountCmd,
	}

	for _, cmd := range subCommands {
		err := RootCmd.AddCommand(cmd)
		if err != nil {
			log.Fatalln(err)
		}
	}
}
