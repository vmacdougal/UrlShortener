package main

import (
	_ "database/sql"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"time"

    _ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5"

   api "retrieve/api/retriever"
   "retrieve/pkg/service"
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
	datacenterID = rand.IntN(32)
	machineID = rand.IntN(32)
	sequenceNum = 0
	currentTime = time.Now()

	// Create service instance.
	retrieveService, err := service.NewRetrieveService(datacenterID, machineID, dbURL, redisURL, log)
	if err != nil {
		log.Error("Could not create the retrieval service")
		return
	}
	service := &api.ApiService{
		Log: log,
		DbURL: dbURL,
		RedisURL: redisURL,
		RetrieveService: retrieveService,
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
