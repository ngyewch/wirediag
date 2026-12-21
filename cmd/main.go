package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/urfave/cli/v3"
)

var (
	version string

	inputFileArg = &cli.StringArg{
		Name:      "input-file",
		UsageText: "(input-file)",
	}
	outputFileArg = &cli.StringArg{
		Name:      "output-file",
		UsageText: "(output-file)",
	}

	app = &cli.Command{
		Name:           "wirediag",
		Usage:          "wirediag",
		Version:        version,
		DefaultCommand: "render",
		Commands: []*cli.Command{
			{
				Name:   "render",
				Usage:  "render",
				Action: doRender,
				Arguments: []cli.Argument{
					inputFileArg,
					outputFileArg,
				},
			},
		},
	}
)

func main() {
	err := app.Run(context.Background(), os.Args)
	if err != nil {
		slog.Error("error",
			slog.Any("err", err),
		)
		os.Exit(1)
	}
}
