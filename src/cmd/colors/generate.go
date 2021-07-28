package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spilliams/colors/src/internal/generate"
	"github.com/spilliams/colors/src/pkg/color"
)

func newGenerateCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "generate RULESFILE",
		Aliases: []string{"g", "gen"},
		Short:   "Generate a set of colors that conform to a list of rules in a rules file",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			colorMap, err := generate.Generator(args[0])
			if err != nil {
				return err
			}
			err = colorMap.Generate()
			if err != nil {
				return err
			}
			genList := colorMap.Generated()
			fmt.Println(genList)
			for name, given := range colorMap.ColorMap {
				c, _ := color.NewFromHex(name, given)
				for _, gen := range genList {
					fmt.Printf("cr from %s to %s: %f\n", c.Name(), gen.Name(), c.ContrastRatio(gen))
				}
			}
			return nil
		},
	}
}

/*
rules looks like:

*/
