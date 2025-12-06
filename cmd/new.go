/*
Copyright © 2025 Lukas Werner <me@lukaswerner.com>
*/
package cmd

import (
	"fmt"
	"log"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/lukasmwerner/job-app/store"
	"github.com/spf13/cobra"
)

// newCmd represents the new command
var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Add new record to the database",
	Run: func(cmd *cobra.Command, args []string) {
		db, err := store.Open()
		if err != nil {
			log.Fatalln(err.Error())
			return
		}
		defer db.Close()
		app := store.Application{}
		applied_at := ""
		applied_at = time.Now().Format("01/02/2006")

		form := huh.NewForm(huh.NewGroup(
			huh.NewInput().
				Title("Company").
				Value(&app.Company),

			huh.NewInput().
				Title("Job").
				Value(&app.Job),

			huh.NewInput().
				Title("Location").
				Value(&app.Location),

			huh.NewInput().
				Title("Resume").
				Value(&app.ResumeRevision),

			huh.NewText().
				Title("Description").
				Value(&app.Description),
		), huh.NewGroup(
			huh.NewInput().
				Title("Applied At").
				Value(&applied_at),

			huh.NewConfirm().
				Title("Hear Back Yet?").
				Affirmative("Yeah!").
				Negative("Nope :(").
				Value(&app.HeardBack),

			huh.NewConfirm().
				Title("Did You Interview?").
				Affirmative("Yeah!").
				Negative("Nope :(").
				Value(&app.Interviewed),

			huh.NewConfirm().
				Title("Rejected?").
				Affirmative("Yeah :(").
				Negative("Nope!").
				Value(&app.Rejected),
		))

		err = form.Run()
		if err != nil {
			log.Fatalln(err)
		}

		app.AppliedAt, err = time.Parse("01/02/2006", applied_at)
		if err != nil {
			log.Fatalln(err)
		}

		id, err := db.AddApplication(&app)
		if err != nil {
			log.Fatalln(err)
		}

		fmt.Printf("Added #%d application\n", id)
	},
}

func init() {
	rootCmd.AddCommand(newCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// newCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// newCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
