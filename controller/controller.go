package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"mongogin/model"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Default connection string (for local development)
const defaultConnectionString = "mongodb://localhost:27017/netflix"
const dbName = "netflix"
const colName = "watchlist"

var collection *mongo.Collection

type manager struct {
	MongoClient     *mongo.Client
	MongoCollection *mongo.Collection
}

// Initialize MongoDB connection
func init() {
	// Get connection string from environment variable or use default
	connectionString := os.Getenv("MONGO_URI")
	if connectionString == "" {
		connectionString = defaultConnectionString
		fmt.Println("Using default MongoDB connection string")
	} else {
		fmt.Println("Using MongoDB connection string from environment")
	}

	clientOptions := options.Client().ApplyURI(connectionString)
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal("Error while connecting to MongoDB:", err)
	}

	err = client.Ping(context.TODO(), readpref.Primary())
	if err != nil {
		log.Fatal("Ping Failed:", err)
	}

	fmt.Println("MongoDB connection successful")
	collection = client.Database(dbName).Collection(colName)
}

// Database operation methods
func (ro *manager) InsertOneMovie(movie *model.Netflix) (interface{}, error) {
	result, err := ro.MongoCollection.InsertOne(context.Background(), movie)
	if err != nil {
		return nil, err
	}
	return result.InsertedID, nil
}

func (ro *manager) FindOneMoviebyID(movieID string) (*model.Netflix, error) {
	var movie model.Netflix
	err := ro.MongoCollection.FindOne(context.Background(),
		bson.D{{Key: "customer_id", Value: movieID}}).Decode(&movie)
	if err != nil {
		return nil, err
	}
	return &movie, nil
}

func (ro *manager) FindAllMovies() ([]model.Netflix, error) {
	result, err := ro.MongoCollection.Find(context.Background(), bson.D{{}})
	if err != nil {
		return nil, err
	}

	var movies []model.Netflix
	err = result.All(context.Background(), &movies)
	if err != nil {
		return nil, fmt.Errorf("results decode error: %s", err.Error())
	}
	return movies, nil
}

func (ro *manager) UpdateMovieByID(movieID string, updateMovie *model.Netflix) (int64, error) {
	result, err := ro.MongoCollection.UpdateOne(context.Background(),
		bson.D{{Key: "customer_id", Value: movieID}},
		bson.D{{Key: "$set", Value: updateMovie}})
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (ro *manager) DeleteMovieByID(movieID string) (int64, error) {
	result, err := ro.MongoCollection.DeleteOne(context.Background(),
		bson.D{{Key: "customer_id", Value: movieID}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (ro *manager) DeleteAllMovies() (int64, error) {
	result, err := ro.MongoCollection.DeleteMany(context.Background(), bson.D{})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

// HTTP Handlers
func GetAllMyMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Origin", "*")

	mgr := &manager{MongoCollection: collection}
	movies, err := mgr.FindAllMovies()
	if err != nil {
		http.Error(w, "Error fetching movies", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(movies)
}

func CreateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Origin", "*")

	var movie model.Netflix
	err := json.NewDecoder(r.Body).Decode(&movie)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	mgr := &manager{MongoCollection: collection}
	insertedID, err := mgr.InsertOneMovie(&movie)
	if err != nil {
		http.Error(w, "Error creating movie", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":     "Movie created successfully",
		"inserted_id": insertedID,
	})
}

func MarkAsWatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Origin", "*")

	params := mux.Vars(r)
	movieID := params["id"]

	mgr := &manager{MongoCollection: collection}

	// Find the movie first
	movie, err := mgr.FindOneMoviebyID(movieID)
	if err != nil {
		http.Error(w, "Movie not found", http.StatusNotFound)
		return
	}

	// Toggle watched status
	movie.Watched = !movie.Watched

	modifiedCount, err := mgr.UpdateMovieByID(movieID, movie)
	if err != nil {
		http.Error(w, "Error updating movie", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":        "Movie updated successfully",
		"modified_count": modifiedCount,
		"watched":        movie.Watched,
	})
}

func DeleteoneMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Origin", "*")

	params := mux.Vars(r)
	movieID := params["id"]

	mgr := &manager{MongoCollection: collection}
	deletedCount, err := mgr.DeleteMovieByID(movieID)
	if err != nil {
		http.Error(w, "Error deleting movie", http.StatusInternalServerError)
		return
	}

	if deletedCount == 0 {
		http.Error(w, "Movie not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":       "Movie deleted successfully",
		"deleted_count": deletedCount,
	})
}

func DeleteAllMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Allow-Control-Allow-Origin", "*")

	mgr := &manager{MongoCollection: collection}
	deletedCount, err := mgr.DeleteAllMovies()
	if err != nil {
		http.Error(w, "Error deleting all movies", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":       "All movies deleted successfully",
		"deleted_count": deletedCount,
	})
}
