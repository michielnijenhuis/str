package main

import (
	"log"

	"github.com/michielnijenhuis/cli"
)

var Version = "1.1.0"

var RootCmd = &cli.Command{
	Name:        "str",
	Description: "String helpers",
	Version:     Version,
	AutoExit:    true,
}

func init() {
	subCommands := []*cli.Command{
		AfterCmd,
		BcryptCmd,
		BeforeCmd,
		BetweenCmd,
		CamelCmd,
		CapitalizeCmd,
		CharAtCmd,
		ContainsCmd,
		EndsWithCmd,
		FromBase64Cmd,
		IsAsciiCmd,
		IsJsonCmd,
		IsUlidCmd,
		IsUrlCmd,
		IsUuidCmd,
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
		UlidCmd,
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
