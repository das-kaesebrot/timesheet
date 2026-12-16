package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"

	"dev.kaesebrot.eu/go/timesheet/internal/handler"
	"dev.kaesebrot.eu/go/timesheet/internal/middleware"
	"dev.kaesebrot.eu/go/timesheet/internal/model"
	"dev.kaesebrot.eu/go/timesheet/internal/renderer"
	"dev.kaesebrot.eu/go/timesheet/internal/repository"
	"dev.kaesebrot.eu/go/timesheet/internal/utility"
	webfiles "dev.kaesebrot.eu/go/timesheet/web"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var (
	Version = "v0.0.1-dev"
	GitHash = "0000000000000000000000000000000000000000"
)

var (
	webStaticFilesRoot = "static"
)

// returns nil if file exists and is read/writable, otherwise returns the underlying err
func checkFileAccess(path string) error {
	// doesnt't exist -> not read/writeable
	if _, err := os.Stat(path); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	return nil
}

func main() {
	if err := Run(); err != nil {
		log.Fatal(err)
	}
}

func Run() error {
	versionFlag := false
	flag.BoolVar(&versionFlag, "v", false, "print version information")
	flag.BoolVar(&versionFlag, "version", false, "print version information")
	flag.Parse()

	if versionFlag {
		fmt.Printf("%v\n", Version)
		return nil
	}

	log.Printf("Version: %v", Version)

	dbFile := path.Clean(os.Getenv("TIMESHEET_DB_FILE"))
	if dbFile == "." {
		dbFile = "timesheet.db"
	}

	log.Printf("Reading SQLite database from '%s'", dbFile)
	err := checkFileAccess(dbFile)

	if errors.Is(err, os.ErrNotExist) {
		log.Printf("database file doesn't exist yet, creating it")
	} else if err != nil {
		return fmt.Errorf("failed reading database file: %w", err)
	}

	db, err := gorm.Open(sqlite.Open(dbFile), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	db.AutoMigrate(&model.User{})
	db.AutoMigrate(&model.TimesheetEntry{})

	timezones, err := utility.GetAllTimezones(true)
	if err != nil {
		return fmt.Errorf("failed to retrieve timezones: %w", err)
	}
	log.Printf("Found OS timezones: %v", timezones)

	repo := repository.New(db)
	renderer, err := renderer.New(webfiles.GetTemplateFS(), ".html", map[string]any{
		"StaticLibsDir":    "/" + webStaticFilesRoot + "/libs",
		"StaticScriptsDir": "/" + webStaticFilesRoot + "/js",
		"Version":          Version,
		"Timezones":        timezones,
		"Weekdays":         utility.GetWeekdays(),
		"DateFormat":       "02.01.2006",
	})
	if err != nil {
		return fmt.Errorf("Error while creating renderer: %w", err)
	}

	h := handler.New(repo, renderer, timezones)

	mux := createMux(h, renderer)

	host := os.Getenv("TIMESHEET_HOST")
	if host == "" {
		host = "[::]"
	}

	port := os.Getenv("TIMESHEET_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on host %s:%s", host, port)
	return http.ListenAndServe(host+":"+port, mux)
}

func createMux(h *handler.Handler, renderer *renderer.Renderer) http.Handler {
	mux := http.NewServeMux()

	var handlerMiddleware = []middleware.Middleware{
		middleware.LoggerMiddleware,
	}

	eh := middleware.ErrorHandler(renderer)
	with := func(fn func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
		return middleware.Chain(eh(fn), handlerMiddleware...)
	}

	mux.Handle(fmt.Sprintf("GET /%s/", webStaticFilesRoot), http.StripPrefix("/"+webStaticFilesRoot+"/", http.FileServerFS(webfiles.GetStaticFS())))
	mux.HandleFunc("/", with(h.Root))

	mux.HandleFunc("GET /favicon.ico", eh(h.GetFavicon))

	usersMux := http.NewServeMux()

	usersMux.HandleFunc("GET /{$}", with(h.GetUsersList))
	usersMux.HandleFunc("POST /{$}", with(h.PostUserNew))
	usersMux.HandleFunc("GET /new", with(h.GetUserNew))
	usersMux.HandleFunc("GET /{id}", with(h.GetUserOverview))
	usersMux.HandleFunc("GET /{id}/edit", with(h.GetUserEdit))
	usersMux.HandleFunc("POST /{id}", with(h.PostUserUpdate))
	usersMux.HandleFunc("POST /{id}/delete", with(h.PostUserDelete))
	usersMux.HandleFunc("POST /{id}/delete-entries", with(h.PostUserEntriesDelete))

	usersMux.HandleFunc("GET /{id}/entries", with(h.GetEntryNew))
	usersMux.HandleFunc("GET /{id}/entries/quick", with(h.GetEntryNewQuick))
	usersMux.HandleFunc("POST /{id}/entries", with(h.PostEntryNew))

	usersMux.HandleFunc("GET /{id}/entries/export", with(h.ExportUser))
	usersMux.HandleFunc("GET /{id}/entries/import", with(h.GetImportEntries))
	usersMux.HandleFunc("POST /{id}/entries/import", with(h.ImportEntriesToUser))

	mux.HandleFunc("GET /entries/{id}/edit", with(h.GetEntryEdit))
	mux.HandleFunc("GET /entries/{id}/delete", with(h.DeleteEntry))
	mux.HandleFunc("POST /entries/{id}", with(h.PostEntryUpdate))
	usersMux.HandleFunc("POST /{id}/entries/delete", with(h.DeleteEntries))

	mux.Handle("/users/", http.StripPrefix("/users", usersMux))

	return mux
}
