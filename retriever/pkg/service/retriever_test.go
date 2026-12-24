package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"math/rand"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	pg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestShortenAndRetrieve(t *testing.T) {
	//set up the database and redis cache
	dbURL := createDB(t)
	err := initDB(dbURL)
	assert.NoError(t, err)
	redisURL := createRedis(t)
	retrieveService, err := NewRetrieveService(0, 0, dbURL, redisURL, slog.Default())
	assert.NoError(t, err)

	//shorten a url and retrieve it
	short, err := insertURL(dbURL, "http://test")
	assert.NoError(t, err)
	original, err := retrieveService.GetOriginalURL(short)
	assert.Equal(t, "http://test", original)

	//retrieve a url that wasn't inserted
	original, err = retrieveService.GetOriginalURL("http://blah")
	assert.Equal(t, "", original)
	assert.Error(t, err)
}


func createDB(t *testing.T) string {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("urlshortener"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(5*time.Second)),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate pgContainer: %s", err)
		}
	})

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	assert.NoError(t, err)
	return connStr

}

func createRedis(t *testing.T) string {
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "redis:alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections"),
	}

	redisC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})

	if err != nil {
		t.Fatalf("Could not start Redis container: %v", err)
	}
	t.Cleanup(func() {
		if err := redisC.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate redis container: %s", err)
		}
	})

	// Get container connection details
	ip, err := redisC.Host(ctx)

	if err != nil {
		t.Fatalf("Failed to get container host: %v", err)
	}

	port, err := redisC.MappedPort(ctx, "6379")

	if err != nil {
		t.Fatalf("Failed to get container port: %v", err)
	}

	return ip + ":" + port.Port()
}

func initDB(dbURL string) error {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return errors.New("Could not connect to the database")
	}
	driver, err := pg.WithInstance(db, &pg.Config{})
	if err != nil {
		return errors.New("Could not create the driver")
	}
	currDir, err := os.Getwd()
	if err != nil {
		return errors.New("Could not find the current directory")
	}
	m, err := migrate.NewWithDatabaseInstance(
		"file://"+currDir+"/../../db/migrate", "postgres", driver)
	if err != nil {
		return errors.New("Could not open the migration path")
	}
	m.Up()
	return nil
}

func insertURL(dbURL string, url string) (string, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return "", errors.New("Could not connect to the database")
	}
	shortURL := "http://short" + strconv.Itoa(rand.Int())
	result, err := db.Exec("INSERT INTO url_mappings (url, shorturl) VALUES ($1, $2)", url, shortURL)
	if err != nil {
		return "", errors.New("Could not save the shortened url to the database")
	}
	if result == nil {

	}
	return shortURL, nil
}
