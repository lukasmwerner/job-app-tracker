/*
Copyright © 2025 Lukas Werner <me@lukaswerner.com>
*/
package cmd

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/lukasmwerner/job-app/store"
	"github.com/spf13/cobra"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit or update any application in the database using a search term",
	Run: func(cmd *cobra.Command, args []string) {
		db, err := store.Open()
		if err != nil {
			log.Fatalln(err.Error())
			return
		}
		defer db.Close()

		query := ""
		if len(args) > 0 {
			query = strings.Join(args, " ")
		} else {
			err = huh.NewForm(
				huh.NewGroup(
					huh.NewInput().
						Title("Search Job Applications:").
						Value(&query),
				),
			).Run()
			if err != nil {
				log.Fatalln(err.Error())
				return
			}
		}

		apps, err := db.FindApplication(query)
		if err != nil {
			log.Fatalln(err.Error())
		}

		app := store.Application{}
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[store.Application]().Title("Which Application Would You Like to Edit?").
					Options(huh.NewOptions(apps...)...).
					Value(&app),
			),
		)
		if len(apps) > 1 {
			err = form.Run()
			if err != nil {
				log.Fatalln(err.Error())
				return
			}
		} else {
			app = apps[0]
		}
		applied_at := ""
		applied_at = app.AppliedAt.Format("01/02/2006")

		form = huh.NewForm(huh.NewGroup(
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

		err = db.UpdateApplication(app.ID, &app)
		if err != nil {
			log.Fatalln(err)
		}

		fmt.Printf("Updated #%d application\n", app.ID)
	},
}

func init() {
	rootCmd.AddCommand(editCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// editCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// editCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
