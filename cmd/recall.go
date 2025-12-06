/*
Copyright © 2025 Lukas Werner <me@lukaswerner.com>
*/
package cmd

import (
	"fmt"
	"log"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lukasmwerner/job-app/store"
	"github.com/spf13/cobra"
)

// recallCmd represents the recall command
var recallCmd = &cobra.Command{
	Use: "recall",
	Run: func(cmd *cobra.Command, args []string) {
		db, err := store.Open()
		if err != nil {
			log.Fatalln(err.Error())
			return
		}
		defer db.Close()

		query := strings.Join(args, " ")
		apps, err := db.FindApplication(query)
		if err != nil {
			log.Fatalln(err.Error())
		}

		if len(apps) == 0 {
			fmt.Println("no results")
			return
		}

		app := apps[0]

		fmt.Printf("%s: #%d\n", labelStyle.Render("ID"), app.ID)
		fmt.Printf("%s: %s\n", labelStyle.Render("Company"), app.Company)
		fmt.Printf("%s: %s\n", labelStyle.Render("Job"), app.Job)
		fmt.Printf("%s: %s\n", labelStyle.Render("Location"), app.Location)
		fmt.Printf("%s: %s\n", labelStyle.Render("Applied At"), app.AppliedAt.Format("01/02/2006"))
		fmt.Printf("%s: %s\n", labelStyle.Render("Resume"), app.ResumeRevision)
		fmt.Printf("%s: %s\n", labelStyle.Render("Heard Back"), checkRenderTerm(app.HeardBack))
		fmt.Printf("%s: %s\n", labelStyle.Render("Interviewed"), checkRenderTerm(app.Interviewed))
		fmt.Printf("%s: %s\n", labelStyle.Render("Rejected"), checkRenderTerm(app.Rejected))
		fmt.Printf("%s: %s\n", labelStyle.Render("Desc"), app.Description)

	},
}

var labelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#83C092"))

func init() {
	rootCmd.AddCommand(recallCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// recallCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// recallCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
