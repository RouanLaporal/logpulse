package cmd

import "github.com/spf13/cobra"

var analyzeCmd = &cobra.Command{
	Use:   "analyze [fichier]",
	Short: "analyze the specified file",
	Long:  "La commande analyze permet d'analyser Le fichier de log fourni en paramètre",
	Example: `
	logpulse analyze file.txt          						# Analyse un fichier
	logpulse analyze file.txt --level ERROR 				# Analyse uniquement les logs avec le niveau de gravité spécifié
	logpulse analyze file.txt --since 2026-12-01T00:00:00Z  # Analyse uniquement les logs à partir de cette date
	logpulse analyze file.txt --until 2026-12-01T00:00:00Z  # Analyse uniquement les logs avant de cette date
	logpulse analyze file.txt --contains database  			# Analyse uniquement les logs contenant le texte spécifié`,

	Args: cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return nil
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
}
