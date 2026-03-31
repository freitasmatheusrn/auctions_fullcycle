package auction

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"fullcycle-auction_go/internal/entity/auction_entity"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func startMongoContainer(ctx context.Context) (testcontainers.Container, string, error) {
	req := testcontainers.ContainerRequest{
		Image:        "mongo:6",
		ExposedPorts: []string{"27017/tcp"},
		WaitingFor:   wait.ForListeningPort("27017/tcp").WithStartupTimeout(60 * time.Second),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, "", err
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, "", err
	}
	port, err := container.MappedPort(ctx, "27017")
	if err != nil {
		return nil, "", err
	}

	uri := fmt.Sprintf("mongodb://%s:%s", host, port.Port())
	return container, uri, nil
}

func TestAuctionAutoClose(t *testing.T) {
	ctx := context.Background()

	container, mongoURI, err := startMongoContainer(ctx)
	if err != nil {
		t.Fatalf("failed to start mongo container: %v", err)
	}
	defer container.Terminate(ctx)

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		t.Fatalf("failed to connect to mongo: %v", err)
	}
	defer client.Disconnect(ctx)

	// Set auction duration; override via AUCTION_DURATION env var before running the test.
	// Defaults to 10s if not set.
	if os.Getenv("AUCTION_DURATION") == "" {
		os.Setenv("AUCTION_DURATION", "10s")
		defer os.Unsetenv("AUCTION_DURATION")
	}
	auctionDuration := getAuctionDuration()

	db := client.Database("auctions_test")
	repo := NewAuctionRepository(db)

	auction, internalErr := auction_entity.CreateAuction(
		"Test Product",
		"Electronics",
		"A test product description for auction",
		auction_entity.New,
	)
	if internalErr != nil {
		t.Fatalf("failed to create auction entity: %v", internalErr)
	}

	if err := repo.CreateAuction(ctx, auction); err != nil {
		t.Fatalf("failed to persist auction: %v", err)
	}

	// Verify auction is Active right after creation
	var result AuctionEntityMongo
	if err := db.Collection("auctions").FindOne(ctx, bson.M{"_id": auction.Id}).Decode(&result); err != nil {
		t.Fatalf("failed to find auction: %v", err)
	}
	if result.Status != auction_entity.Active {
		t.Errorf("expected status Active (%d) right after creation, got %d", auction_entity.Active, result.Status)
	}

	// Wait for the goroutine to close the auction (duration + buffer)
	time.Sleep(auctionDuration + 2*time.Second)

	// Verify auction is now Completed
	if err := db.Collection("auctions").FindOne(ctx, bson.M{"_id": auction.Id}).Decode(&result); err != nil {
		t.Fatalf("failed to find auction after duration: %v", err)
	}
	if result.Status != auction_entity.Completed {
		t.Errorf("expected status Completed (%d) after auction duration, got %d", auction_entity.Completed, result.Status)
	}
}
