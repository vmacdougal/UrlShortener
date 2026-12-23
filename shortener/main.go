package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

   api "shorten/api/shortener"
   "shorten/pkg/service"
)

var (
	base62       []string     //array of base62 characters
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
	dbURL = "postgres://postgres:postgres@localhost:5432/urlshortener?sslmode=disable"
	redisURL = "localhost:6380"
	initBase62()
	initDB()
	datacenterID = rand.IntN(32)
	machineID = rand.IntN(32)
	sequenceNum = 0
	currentTime = time.Now()

	// Create service instance.
	shortenService, err := service.NewShortenService(datacenterID, machineID, dbURL, redisURL, log)
	if err != nil {
		log.Error("Could not create the shortener service", err)
		return
	}
	service := &api.ApiService{
		Pets: map[int64]api.Pet{},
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

func initBase62() {
	for i := range 10 {
		base62 = append(base62, strconv.Itoa(i))
	}
	for r := 'a'; r <= 'z'; r++ {
		stringR := fmt.Sprintf("%c", r)
		base62 = append(base62, stringR)
	}
	for r := 'A'; r <= 'Z'; r++ {
		stringR := fmt.Sprintf("%c", r)
		base62 = append(base62, stringR)
	}
}
func shorten(url string) (string, error) {
	shortened, err := alreadyExists(url)
	if err != nil {
		return "", nil
	}
	if shortened != "" {
		return shortened, nil
	}
	thisTime := time.Now()
	elapsed := thisTime.Sub(currentTime).Milliseconds()
	if elapsed > 1.0 {
		currentTime = thisTime
		sequenceNum = 0
	} else {
		sequenceNum++
	}
	var uniqueID int64
	uniqueID = sequenceNum + int64(machineID<<12) + int64(datacenterID<<17)
	uniqueID += currentTime.UnixMilli()
	encoded := convertToBase62(uniqueID)
	shortened = "https://" + encoded
	saveToDB(url, shortened)
	return shortened, nil
}

// check whether this url has already been shortened
func alreadyExists(url string) (string, error) {
	ctx := context.Background()
	//first check the redis cache
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisURL,
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})
	val, err := rdb.Get(ctx, url).Result()
	if err != nil && err != redis.Nil {
		return "", err
	}
	if val != "" {
		return val, nil
	}

	//now check the db
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return "", errors.New("Could not connect to the database")
	}
	result := db.QueryRowContext(ctx, "SELECT shorturl FROM url_mappings WHERE url = $1", url)
	var short string
	if err = result.Scan(&short); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	//if it's there, insert it into the cache
	rdb.Set(ctx, url, short, time.Hour)
	return short, nil
}

func saveToDB(url, shortened string) error {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return errors.New("Could not connect to the database")
	}
	result, err := db.Exec("INSERT INTO url_mappings (url, shorturl) VALUES ($1, $2)", url, shortened)
	if err != nil {
		return errors.New("Could not save the shortened url to the database")
	}
	if result == nil {

	}
	return nil
}

func convertToBase62(uniqueID int64) string {
	result := ""
	for uniqueID > 0 {
		quotient := uniqueID % 62
		result = base62[quotient] + result
		uniqueID /= 62
	}
	return result
}

func initDB() error {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return errors.New("Could not connect to the database")
	}
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return errors.New("Could not create the driver")
	}
	currDir, err := os.Getwd()
	if err != nil {
		return errors.New("Could not find the current directory")
	}
	m, err := migrate.NewWithDatabaseInstance(
		"file://"+currDir+"/db/migrate", "postgres", driver)
	if err != nil {
		return errors.New("Could not open the migration path")
	}
	m.Up()
	return nil
}
