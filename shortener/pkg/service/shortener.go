package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

)

type ShortenService struct {
	base62       []string     //array of base62 characters
	datacenterID int          // datacenter id
	machineID    int          // machine id within the data center
	currentTime  time.Time    // the current time. Notice whether it changed to know whether to bump the sequence number
	sequenceNum  int64        // sequence number within the current millisecond
	dbURL        string       // url to connect to the database
	redisURL     string       // url to connect to Redis
	log          *slog.Logger // logger
}

func NewShortenService(datacenterID, machineID int, dbURL, redisURL string, log *slog.Logger) (*ShortenService, error) {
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
	shortenService := ShortenService {
		datacenterID: datacenterID,
		machineID: machineID,
		currentTime: time.Now(),
		sequenceNum: 0,
		dbURL: dbURL,
		redisURL: redisURL,
		log: log,
		base62: initBase62(),
	}
	return &shortenService, nil
}

func (s *ShortenService) Shorten(url string) (string, error) {
	shortened, err := s.alreadyExists(url)
	if err != nil {
		return "", nil
	}
	if shortened != "" {
		return shortened, nil
	}
	thisTime := time.Now()
	elapsed := thisTime.Sub(s.currentTime).Milliseconds()
	if elapsed > 1.0 {
		s.currentTime = thisTime
		s.sequenceNum = 0
	} else {
		s.sequenceNum++
	}
	var uniqueID int64
	uniqueID = s.sequenceNum + int64(s.machineID<<12) + int64(s.datacenterID<<17)
	uniqueID += s.currentTime.UnixMilli()
	encoded := s.convertToBase62(uniqueID)
	shortened = "https://" + encoded
	s.saveToDB(url, shortened)
	return shortened, nil
}

//get the original url if we have it
func (s *ShortenService) GetOriginalURL(url string) (string, error) {
	ctx := context.Background()
	//first check the redis cache
	rdb := redis.NewClient(&redis.Options{
		Addr:     s.redisURL,
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})
	val, err := rdb.Get(ctx, "short:" + url).Result()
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
	rdb.Set(ctx, "original:" + original, url, time.Hour)
	rdb.Set(ctx, "short:" + url, original, time.Hour)
	return original, nil
	
}

// check whether this url has already been shortened
func (s *ShortenService) alreadyExists(url string) (string, error) {
	ctx := context.Background()
	//first check the redis cache
	rdb := redis.NewClient(&redis.Options{
		Addr:     s.redisURL,
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})
	val, err := rdb.Get(ctx, "original:" + url).Result()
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
	result := db.QueryRowContext(ctx, "SELECT shorturl FROM url_mappings WHERE url = $1", url)
	var short string
	if err = result.Scan(&short); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	//if it's there, insert it into the cache in both directions
	rdb.Set(ctx, "original:" + url, short, time.Hour)
	rdb.Set(ctx, "short:" + short, url, time.Hour)
	return short, nil
}

func (s *ShortenService) saveToDB(url, shortened string) error {
	db, err := sql.Open("postgres", s.dbURL)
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

func (s *ShortenService) convertToBase62(uniqueID int64) string {
	result := ""
	for uniqueID > 0 {
		quotient := uniqueID % 62
		result = s.base62[quotient] + result
		uniqueID /= 62
	}
	return result
}

func initBase62() []string{
	var base62 []string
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
	return base62
}
