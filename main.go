package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Arguments: []cli.Argument{
			&cli.Int8Arg{Name: "day"},
			&cli.StringArg{Name: "path", UsageText: "Path to the input data file"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			day := cmd.Int8Arg("day")
			inputPath := cmd.StringArg("path")

			problemInput, _ := readLinesFromFile(inputPath)

			var solution string
			switch day {
			case 1:
				solution = solve(problemInput)
			default:
				solution = "Solution for day not yet implemented or invalid day."
			}

			fmt.Printf("Solution:\n%s\n", solution)
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
