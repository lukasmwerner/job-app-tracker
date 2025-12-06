/*
Copyright © 2025 Lukas Werner <me@lukaswerner.com>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/charmbracelet/x/term"
	"github.com/lukasmwerner/job-app/store"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Display all records in a terminal table",
	Run: func(cmd *cobra.Command, args []string) {
		db, err := store.Open()
		if err != nil {
			log.Fatalln(err.Error())
			return
		}
		defer db.Close()

		var apps []store.Application
		if len(args) > 0 {
			query := strings.Join(args, " ")
			apps, err = db.FindApplication(query)
			if err != nil {
				log.Fatalln(err.Error())
			}
		} else {
			apps, err = db.GetAllApplications()
			if err != nil {
				log.Fatalln(err.Error())
			}
		}

		t := table.New().
			Border(lipgloss.NormalBorder()).
			Headers("App ID", "Company", "Job", "Location", "Description", "Resume", "AppliedAt", "Heard Back", "Interviewed", "Rejected")
		for _, app := range apps {
			t.Row(
				strconv.Itoa(app.ID),
				app.Company,
				app.Job,
				clip(app.Location, 120),
				clip(app.Description, 120),
				app.ResumeRevision,
				app.AppliedAt.Format("01/02/2006"),
				checkRenderTerm(app.HeardBack),
				checkRenderTerm(app.Interviewed),
				checkRenderTerm(app.Rejected),
			)
		}
		termWidth, _, err := term.GetSize(os.Stdout.Fd())
		t.Width(termWidth)
		fmt.Println(t.String())

	},
}

var crossStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F85552"))
var checkStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#8DA102"))

func checkRenderTerm(b bool) string {
	if b {
		return checkStyle.Render("✓")
	}
	return crossStyle.Render("❌")
}

func clip(str string, chars int) string {
	if len(str) > chars {
		return str[:chars-3] + "..."
	}
	return str
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
