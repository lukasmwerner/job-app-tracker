package store

import (
	"database/sql"
	"fmt"
	"os"
	"path"
	"time"

	"github.com/lukasmwerner/job-app/util"
	_ "modernc.org/sqlite"
)

type Application struct {
	ID             int
	Company        string
	Job            string
	Location       string
	Description    string
	ResumeRevision string
	AppliedAt      time.Time

	HeardBack   bool
	Interviewed bool
	Rejected    bool
}

func (app Application) String() string {
	return fmt.Sprintf("%d - %s - %s", app.ID, app.Company, app.Job)
}

type DB struct {
	db *sql.DB
}

func Open() (*DB, error) {
	homedir, _ := os.UserHomeDir()
	storeLoc := path.Join(homedir, ".config", "jobs")
	util.EnsureDirExists(storeLoc)
	db, err := sql.Open("sqlite", path.Join(storeLoc, "applications.db"))

	if err != nil {
		return nil, err
	}

	db.Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS applications USING fts5(company, job, location, resume, description, applied_at, heard_back, interviewed, rejected);`)

	return &DB{
		db: db,
	}, nil
}

func (db *DB) Close() {
	db.db.Close()
}

const timeFormat = "2006-01-02 15:04:05"

func (db *DB) AddApplication(app *Application) (int64, error) {
	res, err := db.db.Exec(
		`INSERT INTO applications (
			company,
			job,
			location,
			description,
			resume,
			applied_at,
			heard_back,
			interviewed,
			rejected
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);`,
		app.Company,
		app.Job,
		app.Location,
		app.Description,
		app.ResumeRevision,
		app.AppliedAt.Format(timeFormat),
		app.HeardBack,
		app.Interviewed,
		app.Rejected,
	)
	if err != nil {
		return -1, err
	}
	id, err := res.LastInsertId()
	return id, err
}

func (db *DB) GetAllApplications() ([]Application, error) {
	rows, err := db.db.Query(`SELECT
			rowid,
			company,
			job,
			location,
			description,
			applied_at,
			resume,
			heard_back,
			interviewed,
			rejected
		 FROM applications;`)
	apps := []Application{}
	if err != nil {
		return apps, err
	}
	for rows.Next() {
		app := Application{}
		applied_at_text := ""
		err = rows.Scan(&app.ID, &app.Company, &app.Job, &app.Location, &app.Description, &applied_at_text, &app.ResumeRevision, &app.HeardBack, &app.Interviewed, &app.Rejected)
		if err != nil {
			return apps, err
		}

		t, err := time.Parse(timeFormat, applied_at_text)
		if err != nil {
			return apps, err
		}
		app.AppliedAt = t
		apps = append(apps, app)

	}
	return apps, nil
}
func (db *DB) FindApplication(query string) ([]Application, error) {
	rows, err := db.db.Query(`SELECT
			rowid,
			company,
			job,
			location,
			description,
			resume,
			applied_at,
			heard_back,
			interviewed,
			rejected
		 FROM applications WHERE applications MATCH ?;`, query)
	apps := []Application{}
	if err != nil {
		return apps, err
	}
	for rows.Next() {
		app := Application{}
		applied_at_text := ""
		err = rows.Scan(&app.ID, &app.Company, &app.Job, &app.Location, &app.Description, &app.ResumeRevision, &applied_at_text, &app.HeardBack, &app.Interviewed, &app.Rejected)
		if err != nil {
			return apps, err
		}

		t, err := time.Parse(timeFormat, applied_at_text)
		if err != nil {
			return apps, err
		}
		app.AppliedAt = t
		apps = append(apps, app)

	}
	return apps, nil
}

func (db *DB) UpdateApplication(id int, app *Application) error {
	_, err := db.db.Exec(`UPDATE applications
		SET company = ?,
			job = ?,
			location = ?,
			description = ?,
			resume = ?,
			applied_at = ?,
			heard_back = ?,
			interviewed = ?,
			rejected = ?
		WHERE
			rowid = ?;`,
		app.Company,
		app.Job,
		app.Location,
		app.Description,
		app.ResumeRevision,
		app.AppliedAt.Format(timeFormat),
		app.HeardBack,
		app.Interviewed,
		app.Rejected,
		id,
	)
	return err
}

func (db *DB) QuerySQL(query string, args ...any) ([]Application, error) {
	rows, err := db.db.Query(query, args...)
	apps := []Application{}
	if err != nil {
		return apps, err
	}
	for rows.Next() {
		app := Application{}
		applied_at_text := ""
		err = rows.Scan(&app.ID, &app.Company, &app.Job, &app.Location, &app.Description, &app.ResumeRevision, &applied_at_text, &app.HeardBack, &app.Interviewed, &app.Rejected)
		if err != nil {
			return apps, err
		}

		t, err := time.Parse(timeFormat, applied_at_text)
		if err != nil {
			return apps, err
		}
		app.AppliedAt = t
		apps = append(apps, app)
	}
	return apps, nil
}
