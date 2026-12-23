package api

import (
	"context"
	"testing"
	"time"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestHealth(t *testing.T) {
	ctx := context.Background()
	dbURL := createDB(t)
	redisURL := createRedis(t)

	//first check the successful path
	apiService := ApiService {
		DbURL: dbURL,
		RedisURL: redisURL,
	}
	result, err := apiService.HealthCheck(ctx)
	assert.NoError(t, err, "The health check should be successful")
	assert.Equal(t, &HealthCheckOK{}, result)

	//now without being able to connect to the db
	apiService.DbURL = ""
	result, err = apiService.HealthCheck(ctx)
	assert.Error(t, err, "The health check should be unsuccessful")
	assert.Equal(t, &HealthCheckInternalServerError{}, result)

	//now without being able to connect to redis
	apiService.DbURL = dbURL
	apiService.RedisURL = ""
	result, err = apiService.HealthCheck(ctx)
	assert.Error(t, err, "The health check should be unsuccessful")
	assert.Equal(t, &HealthCheckInternalServerError{}, result)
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
