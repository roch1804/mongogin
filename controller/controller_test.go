package controller

import (
	"context"
	"log"
	"mongogin/model"
	"testing"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

func newMongoClient() *mongo.Client {
	mongoTestClient, err := mongo.Connect(context.Background(),
		options.Client().ApplyURI("mongodb+srv://rohanchourasia:Rohan123@rohandb.ifmos.mongodb.net/?retryWrites=true&w=majority&appName=RohanDB"))

	if err != nil {
		log.Fatal("Error while connecting MongoDB", err)
	}
	log.Println("Successfully connected to MongoDB")

	err = mongoTestClient.Ping(context.Background(), readpref.Primary())
	if err != nil {
		log.Fatal("Ping Failed", err)
	}
	log.Println("Ping Success")

	return mongoTestClient
}

func TestMongoOperations(t *testing.T) {
	mongoTestClient := newMongoClient()
	defer mongoTestClient.Disconnect(context.Background())

	// Generate unique customer IDs
	cust1 := uuid.New().String()
	cust2 := uuid.New().String()

	// Use test collection to avoid interfering with production data
	coll := mongoTestClient.Database("netflix").Collection("customer_test")

	// Create manager instance
	mgr := &manager{
		MongoClient:     mongoTestClient,
		MongoCollection: coll,
	}

	// Test data
	movie1 := &model.Netflix{
		ID:      cust1,
		Movie:   "Stranger Things",
		Watched: false,
	}

	movie2 := &model.Netflix{
		ID:      cust2,
		Movie:   "The Crown",
		Watched: true,
	}

	// Test 1: Insert movies
	t.Run("Insert Movies", func(t *testing.T) {
		insertedID1, err := mgr.InsertOneMovie(movie1)
		if err != nil {
			t.Errorf("Failed to insert movie1: %v", err)
		}
		if insertedID1 == nil {
			t.Error("Expected inserted ID, got nil")
		}
		t.Logf("Movie1 inserted with ID: %v", insertedID1)

		insertedID2, err := mgr.InsertOneMovie(movie2)
		if err != nil {
			t.Errorf("Failed to insert movie2: %v", err)
		}
		if insertedID2 == nil {
			t.Error("Expected inserted ID, got nil")
		}
		t.Logf("Movie2 inserted with ID: %v", insertedID2)
	})

	// Test 2: Find one movie by ID
	t.Run("Find One Movie", func(t *testing.T) {
		foundMovie, err := mgr.FindOneMoviebyID(cust1)
		if err != nil {
			t.Errorf("Failed to find movie: %v", err)
		}
		if foundMovie.Movie != "Stranger Things" {
			t.Errorf("Expected movie 'Stranger Things', got '%s'", foundMovie.Movie)
		}
		if foundMovie.Watched != false {
			t.Errorf("Expected watched status false, got %v", foundMovie.Watched)
		}
		t.Logf("Found movie: %+v", foundMovie)
	})

	// Test 3: Find all movies
	t.Run("Find All Movies", func(t *testing.T) {
		movies, err := mgr.FindAllMovies()
		if err != nil {
			t.Errorf("Failed to find all movies: %v", err)
		}
		if len(movies) < 2 {
			t.Errorf("Expected at least 2 movies, got %d", len(movies))
		}
		t.Logf("Found %d movies", len(movies))
		for i, movie := range movies {
			t.Logf("Movie %d: %+v", i+1, movie)
		}
	})

	// Test 4: Update movie (toggle watched status)
	t.Run("Update Movie", func(t *testing.T) {
		// Toggle watched status
		updatedMovie := &model.Netflix{
			ID:      cust1,
			Movie:   "Stranger Things",
			Watched: true, // Changed from false to true
		}

		modifiedCount, err := mgr.UpdateMovieByID(cust1, updatedMovie)
		if err != nil {
			t.Errorf("Failed to update movie: %v", err)
		}
		if modifiedCount != 1 {
			t.Errorf("Expected 1 modified document, got %d", modifiedCount)
		}

		// Verify the update
		foundMovie, err := mgr.FindOneMoviebyID(cust1)
		if err != nil {
			t.Errorf("Failed to find updated movie: %v", err)
		}
		if foundMovie.Watched != true {
			t.Errorf("Expected watched status true after update, got %v", foundMovie.Watched)
		}
		t.Logf("Updated movie: %+v", foundMovie)
	})

	// Test 5: Delete one movie
	t.Run("Delete One Movie", func(t *testing.T) {
		deletedCount, err := mgr.DeleteMovieByID(cust1)
		if err != nil {
			t.Errorf("Failed to delete movie: %v", err)
		}
		if deletedCount != 1 {
			t.Errorf("Expected 1 deleted document, got %d", deletedCount)
		}

		// Verify deletion
		_, err = mgr.FindOneMoviebyID(cust1)
		if err == nil {
			t.Error("Expected error when finding deleted movie, got nil")
		}
		t.Logf("Successfully deleted movie with ID: %s", cust1)
	})

	// Test 6: Delete all movies
	t.Run("Delete All Movies", func(t *testing.T) {
		deletedCount, err := mgr.DeleteAllMovies()
		if err != nil {
			t.Errorf("Failed to delete all movies: %v", err)
		}
		if deletedCount == 0 {
			t.Error("Expected to delete at least some movies")
		}

		// Verify all movies deleted
		movies, err := mgr.FindAllMovies()
		if err != nil {
			t.Errorf("Failed to find movies after deletion: %v", err)
		}
		if len(movies) != 0 {
			t.Errorf("Expected 0 movies after deletion, got %d", len(movies))
		}
		t.Logf("Successfully deleted all movies. Total deleted: %d", deletedCount)
	})
}

func TestMongoConnection(t *testing.T) {
	client := newMongoClient()
	defer client.Disconnect(context.Background())

	// Test database ping
	err := client.Ping(context.Background(), readpref.Primary())
	if err != nil {
		t.Errorf("MongoDB ping failed: %v", err)
	} else {
		t.Log("MongoDB connection test passed")
	}
}
