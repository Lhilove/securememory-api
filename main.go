package main

import (
	"SecureMemory/controllers"
	"SecureMemory/models"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("API for SecureMemory")
	r := mux.NewRouter()

	//seeding
	models.Users = append(models.Users, models.User{
		// using UUID is more secure than rand.Intn(100)
		UserId:   uuid.New().String(),
		FullName: "Jeff Alex",
		Email:    "jeff.alex@example.com",
		Age:      21,
		Password: "password123",
	})
	models.Users = append(models.Users, models.User{
		UserId:   uuid.New().String(),
		FullName: "John Smith",
		Email:    "john.smith@gmail.com",
		Age:      22,
		Password: "password12",
	})
	models.Users = append(models.Users, models.User{
		UserId:   uuid.New().String(),
		FullName: "Tobi Ajala",
		Email:    "Tobi.ajala@apple.com",
		Age:      27,
		Password: "password101",
	})
	// routing
	r.HandleFunc("/", controllers.ServeHome).Methods("GET")
	r.HandleFunc("/users", controllers.GetAllUsers).Methods("GET")
	r.HandleFunc("/users/{id}", controllers.GetOneUser).Methods("GET")
	r.HandleFunc("/users", controllers.CreateUser).Methods("POST")
	r.HandleFunc("/users/{id}", controllers.UpdateUser).Methods("PUT")
	r.HandleFunc("/users/{id}", controllers.DeleteUser).Methods("DELETE")

	// listen to port
	log.Fatal(http.ListenAndServe(":9000", r))
}
