package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Contact struct {
	Id bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name string `bson:"name" json:"name"`
	Email string `bson:"email" json:"email"`
	Phone string `bson:"phone" json:"phone"`
}

func Create (w http.ResponseWriter, r *http.Request) {
	var contact Contact
	err := json.NewDecoder(r.Body).Decode(&contact)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	
	// Insert validation of data here

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := contactsCollection.InsertOne(ctx, contact)
	if err != nil {
		http.Error(w, "Failed to insert contact", http.StatusInternalServerError)
		return
	}

	contact.Id = result.InsertedID.(bson.ObjectID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(contact)
}

func Read (w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := contactsCollection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, "Failed to get contacts", http.StatusInternalServerError)
		return
	}

	var contacts []Contact
	if err := result.All(ctx, &contacts); err != nil {
    	http.Error(w, "Failed to get contacts", http.StatusInternalServerError)
    	return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusFound)
	json.NewEncoder(w).Encode(contacts)
}

func Update (w http.ResponseWriter, r *http.Request) {
	var contactToBeUpdated Contact
	err := json.NewDecoder(r.Body).Decode(&contactToBeUpdated)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	
	// Insert validation of data here

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var updatedContact Contact
	err = contactsCollection.FindOneAndUpdate(ctx, bson.M{"_id": contactToBeUpdated.Id}, bson.M{"$set": contactToBeUpdated}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updatedContact)
	if err != nil {
		http.Error(w, "Failed to update contact", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(updatedContact)
}

func Delete (w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		http.Error(w, "Invalid id parameter", http.StatusBadRequest)
		return
	}
	
	err = contactsCollection.FindOneAndDelete(ctx, bson.M{"_id": objectID}).Err()

	if err != nil {
		http.Error(w, "Failed to delete contact", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Contact deleted successfully"})
}

var contactsCollection *mongo.Collection

func main() {
	
	// MongoDB Setup
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	// 1. Define your connection string
	uri := os.Getenv("MONGODB_URI")
	// 2. Connect using the v2 signature (No context required as the first argument anymore)
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("Failed to create Mongo client: %v", err)
	}
	// 3. Ensure resources are cleaned up when main exits
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Fatalf("Failed to disconnect: %v", err)
		}
	}()
	// 4. Verify connection using a timeout context
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Could not ping database: %v", err)
	}

	fmt.Println("Successfully connected and pinged MongoDB (v2)")
	//End of MongoDB Setup

	contactsCollection = client.Database("crud_golang").Collection("contacts")

	mux := http.NewServeMux()

	mux.HandleFunc("/contacts", func(w http.ResponseWriter, r *http.Request){
		switch r.Method {
		case http.MethodPost:
			Create(w, r)
		case http.MethodGet:
			Read(w, r)
		case http.MethodPut:
			Update(w, r)
		case http.MethodDelete:
			Delete(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
