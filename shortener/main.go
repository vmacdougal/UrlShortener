package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5"

   api "shorten/api/shortener"
   "shorten/pkg/service"
)

var (
	datacenterID int          // datacenter id
	machineID    int          // machine id within the data center
	currentTime  time.Time    // the current time. Notice whether it changed to know whether to bump the sequence number
	sequenceNum  int64        // sequence number within the current millisecond
	dbURL        string       // url to connect to the database
	redisURL     string       // url to connect to Redis
	log          *slog.Logger // logger
)

func main() {
	log = slog.Default()
	dbURL = "postgres://postgres:postgres@urlshortener-db-1:5432/urlshortener?sslmode=disable"
	redisURL = "redis:6379"
	err := initDB()
	if err != nil {
		log.Error("Failed to initialize the database: " + err.Error())
	}
	datacenterID = rand.IntN(32)
	machineID = rand.IntN(32)
	sequenceNum = 0
	currentTime = time.Now()

	// Create service instance.
	shortenService, err := service.NewShortenService(datacenterID, machineID, dbURL, redisURL, log)
	if err != nil {
		log.Error("Could not create the shortener service")
		return
	}
	service := &api.ApiService{
		Log: log,
		DbURL: dbURL,
		RedisURL: redisURL,
		ShortenService: shortenService,
	}
	// Create generated server.
	srv, err := api.NewServer(service)
	if err != nil {
		log.Error(err.Error())
	}
	if err := http.ListenAndServe(":8080", srv); err != nil {
		log.Error(err.Error())
	}
}

func initDB() error {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return fmt.Errorf("Could not connect to the database: %w", err)
	}
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Error(err.Error())
		return fmt.Errorf("Could not create the postgres driver: %w", err)
	}
	currDir, err := os.Getwd()
	if err != nil {
		return errors.New("Could not find the current directory to set up the database")
	}
	m, err := migrate.NewWithDatabaseInstance(
		"file://"+currDir+"/db/migrate", "postgres", driver)
	if err != nil {
		return fmt.Errorf("Could not open the migration path: %w", err)
	}
	err = m.Up()
	if err != nil && err.Error() != "no change" {
		return fmt.Errorf("Could not migrate the database: %w", err)
	}
	log.Info("Successfully migrated the database")
	return nil
}
