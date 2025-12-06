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

// sqlCmd represents the sql command
var sqlCmd = &cobra.Command{
	Use:   "sql <query>",
	Short: "Query job applications with SQL",
	Long: `Execute a SQL query against the applications database.
	
Examples:
  job-app sql "SELECT rowid, company, job, location, resume, description FROM applications WHERE company LIKE '%Microsoft%'"
  job-app sql "SELECT rowid, company, job, description FROM applications WHERE description LIKE '%100k%' OR description LIKE '%$100%'"
  job-app sql "SELECT rowid, company, job, location, description FROM applications ORDER BY company"`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		db, err := store.Open()
		if err != nil {
			log.Fatalln(err.Error())
			return
		}
		defer db.Close()

		query := strings.Join(args, " ")

		apps, err := db.QuerySQL(query)
		if err != nil {
			log.Fatalln(err.Error())
			return
		}

		if len(apps) == 0 {
			fmt.Println("No results found")
			return
		}

		t := table.New().
			Border(lipgloss.NormalBorder()).
			Headers("App ID", "Company", "Job", "Location", "Description", "AppliedAt", "Heard Back", "Interviewed", "Rejected")
		for _, app := range apps {
			t.Row(
				strconv.Itoa(app.ID),
				app.Company,
				app.Job,
				clip(app.Location, 120),
				clip(app.Description, 120),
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

func init() {
	rootCmd.AddCommand(sqlCmd)
}
