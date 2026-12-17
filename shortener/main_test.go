package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestShorten(t *testing.T) {
	//set up the database and redis cache
	initBase62()
	dbURL = createDB(t)
	initDB()
	redisURL = createRedis(t)

	//shorten a url
	short, err := shorten("http://test")
	assert.Equal(t, 15, len(short))
	assert.NoError(t, err)

	//shorten the same one again and the url should be the same
	short2, err := shorten("http://test")
	assert.Equal(t, short, short2)
	assert.NoError(t, err)

	//shorten a different url. The first characters should be the same
	short3, err := shorten("http://test2")
	assert.Equal(t, 15, len(short3))
	assert.Equal(t, short[:11], short3[:11])
	assert.NoError(t, err)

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
