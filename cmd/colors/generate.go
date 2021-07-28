package main

func newGenerateCmd() *cobra.Command {
	return &cobra.Command{
		Use: "generate RULESFILE"
		Aliases: []string{"g", "gen"},
		Short: "Generate a set of colors that conform to a list of rules in a rules file",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		}
	}
}
