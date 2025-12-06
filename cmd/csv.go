/*
Copyright © 2025 Lukas Werner <me@lukaswerner.com>
*/
package cmd

import (
	"encoding/csv"
	"log"
	"os"
	"strconv"

	"github.com/lukasmwerner/job-app/store"
	"github.com/spf13/cobra"
)

// csvCmd represents the csv command
var csvCmd = &cobra.Command{
	Use:   "csv",
	Short: "Output all records to stdout in a csv format",
	Run: func(cmd *cobra.Command, args []string) {
		db, err := store.Open()
		if err != nil {
			log.Fatalln(err.Error())
			return
		}
		defer db.Close()

		apps, err := db.GetAllApplications()
		if err != nil {
			log.Fatalln(err.Error())
		}

		w := csv.NewWriter(os.Stdout)
		w.Write([]string{"App ID", "Company", "Job", "Location", "Resume", "Description", "AppliedAt", "Heard Back", "Interviewed", "Rejected"})
		for _, app := range apps {
			w.Write([]string{
				strconv.Itoa(app.ID),
				app.Company,
				app.Job,
				app.Location,
				app.ResumeRevision,
				app.Description,
				app.AppliedAt.Format("01/02/2006"),
				checkRenderCsv(app.HeardBack),
				checkRenderCsv(app.Interviewed),
				checkRenderCsv(app.Rejected),
			})
		}
		w.Flush()
	},
}

func checkRenderCsv(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func init() {
	rootCmd.AddCommand(csvCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// csvCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// csvCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
