package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type RetrieveService struct {
	datacenterID int          // datacenter id
	machineID    int          // machine id within the data center
	currentTime  time.Time    // the current time. Notice whether it changed to know whether to bump the sequence number
	sequenceNum  int64        // sequence number within the current millisecond
	dbURL        string       // url to connect to the database
	redisURL     string       // url to connect to Redis
	log          *slog.Logger // logger
}

func NewRetrieveService(datacenterID, machineID int, dbURL, redisURL string, log *slog.Logger) (*RetrieveService, error) {
	if datacenterID < 0 || datacenterID > 31 {
		return nil, errors.New("data center id must be 0-31")
	}
	if machineID < 0 || machineID > 31 {
		return nil, errors.New("machine id must be 0-31")
	}
	if dbURL == "" {
		return nil, errors.New("database url must not be empty")
	}
	if redisURL == "" {
		return nil, errors.New("redis url must not be empty")
	}
	retrieveService := RetrieveService{
		datacenterID: datacenterID,
		machineID:    machineID,
		currentTime:  time.Now(),
		sequenceNum:  0,
		dbURL:        dbURL,
		redisURL:     redisURL,
		log:          log,
	}
	return &retrieveService, nil
}

// get the original url if we have it
func (s *RetrieveService) GetOriginalURL(url string) (string, error) {
	ctx := context.Background()
	//first check the redis cache
	rdb := redis.NewClient(&redis.Options{
		Addr:     s.redisURL,
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})
	val, err := rdb.Get(ctx, "short:"+url).Result()
	if err != nil && err != redis.Nil {
		return "", err
	}
	if val != "" {
		return val, nil
	}
	//now check the db
	db, err := sql.Open("postgres", s.dbURL)
	if err != nil {
		return "", errors.New("Could not connect to the database")
	}
	result := db.QueryRowContext(ctx, "SELECT url FROM url_mappings WHERE shorturl = $1", url)
	var original string
	if err = result.Scan(&original); err != nil {
		return "", errors.New("Short url " + url + " is unknown")
	}
	//if it's there, insert it into the cache in both directions
	rdb.Set(ctx, "original:"+original, url, time.Hour)
	rdb.Set(ctx, "short:"+url, original, time.Hour)
	return original, nil

}
