package controllers

import (
	"SecureMemory/models"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func ServeHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to SecureMemory API</h1>"))

}

func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all Users")

	// set header to content type json to prevent browser from parsing it as html which can be vulnerable to XSS attack
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.Users)
}

func GetOneUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get one User")
	w.Header().Set("Content-Type", "application/json")

	// grab id from request using mux.Vars(r) which returns a map of the URL parameters, in this case we are looking for the "id" parameter. This allows us to extract the value of the "id" parameter from the URL and use it to find the corresponding course in our fake database.
	// extracting URL parameters, if this goes directly into database without parameterization it is vulnerable to SQLi attack, but since we are using a fake DB it is not vulnerable to SQLi attack, but in real world application it is important to use parameterized queries to prevent SQLi attacks.
	params := mux.Vars(r)

	// loop through users, find matching id and return the response
	for _, u := range models.Users {
		if u.UserId == params["id"] {
			json.NewEncoder(w).Encode(u)
			return
		}
	}

	json.NewEncoder(w).Encode("No user found with given id")
}
func CreateUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create one course")
	w.Header().Set("Content-Type", "application/json")

	// what if body is empty
	if r.Body == nil {
		json.NewEncoder(w).Encode("Name cannot be empty")
		return
	}

	// what about - {}

	var user models.User
	_ = json.NewDecoder(r.Body).Decode(&user)
	if user.IsEmpty() {
		json.NewEncoder(w).Encode("No data inside JSON")
		return
	}

	// TODO check only if title is duplicate
	// loop, title matches with course.Coursename, JSON response
	// for index, course := range courses {
	// 	if course.CourseName ==  {
	// 		courses = append(courses, course)
	// 		// TODO send a confirm or deny response
	// 		json.NewEncoder(w).Encode("Course successfully Added")
	// 	}
	// }
	// json.NewEncoder(w).Encode("Course already exists!")

	// generate a unique ID, string
	// append course into courses

	// security observation: UUID is better for prod
	user.UserId = uuid.New().String()
	models.Users = append(models.Users, user)
	json.NewEncoder(w).Encode(map[string]string{
		// this avoids excessive data exposure
		"message": "user created successfully",
		"userid":  user.UserId,
	})
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Update User")
	w.Header().Set("Content-Type", "application/json")

	// first - grab id from req

	params := mux.Vars(r)

	// loop, id, remove, add with my ID (the id gotten in the param)

	for index, u := range models.Users {
		if u.UserId == params["id"] {
			models.Users = append(models.Users[:index], models.Users[index+1:]...)
			var User models.User
			_ = json.NewDecoder(r.Body).Decode(&User)
			User.UserId = params["id"]
			models.Users = append(models.Users, User)
			json.NewEncoder(w).Encode(map[string]string{
				// this prevent excessive data exposure
				"message": "user has been updated",
				"userid":  u.UserId,
			})
			return
		}
	}

	// TODO- send a response when id is not found
	var user models.User

	if user.UserId != params["id"] {
		json.NewEncoder(w).Encode("user id not found")
		return
	}

}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete one user")
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for index, u := range models.Users {
		if u.UserId == params["id"] {
			// remove user from slice
			models.Users = append(models.Users[:index], models.Users[index+1:]...)
			// return success message
			json.NewEncoder(w).Encode("User deleted successfully")
			return
		}
	}

	// user not found response
	json.NewEncoder(w).Encode("User email not found")
}
