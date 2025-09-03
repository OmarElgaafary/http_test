package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
)

type Server struct {
}


 type User struct {
	FirstName string
	LastName string
	Id string
 }


var filePath string = "my-user.json"

func (s *Server) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Check method

	// Create switch statement to check wether the HTTP method was a POST or PUT method
	// if the method is not POST or PUT, return an error statement in the default case

	//	Check errors & parse body	

	// Check if the incoming request's header has a 'content-type of = "application/json"'; if not return an error statement
	// Use the ioutil package to parse the body response using ioutil.readall(r.body) and pass it the request's body

	// the parsed body should include an array of bytes ([]byte); and so you should parse it using json.unmarshal
	// whilst using json.unmarshal you should have an existing variable to store the parsed body into 

	defer r.Body.Close()


	switch r.Method {
	case http.MethodPost, http.MethodPut:
		if contentType := r.Header.Get("content-type"); contentType != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			log.Fatal("Request of invalid content-type; content-type must be 'application/json'")
		}

		var Users []User

		if _ , err := os.Stat(filePath); err != nil {
			Users = []User{}	
		} else {
			data , err := os.ReadFile(filePath)

			if err != nil {
				log.Fatalf("Failed to read from file %v", filePath)
			}

			err = json.Unmarshal(data, &Users)
		}


		body , err := io.ReadAll(r.Body)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Fatal("Server failed to read request body.")
		}


		if err != nil {
			log.Fatal("Failed to store read data into users array.")
		}


		var newUser User
		err = json.Unmarshal(body, &newUser)

		for _, val := range Users {
			if val.Id == newUser.Id {
				w.WriteHeader(http.StatusBadRequest)
				log.Printf("User with ID '%v' already stored in the users array.", newUser.Id)
				return
			}
		}

		Users = append(Users, newUser)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Fatal("Error pasing JSON data.")
		}

		usersJSON, err := json.MarshalIndent(Users, "", "  ")

		if err != nil {
			log.Fatal("Failed to convert users array to json data.")
		}

		err = os.WriteFile(filePath, usersJSON, 0644)

		if err != nil {
			log.Fatalf("Fatal to write JSON data to file %v.", filePath)
		}


	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		log.Fatal("Invalid HTTP method.")
	}

}

func (s *Server) GetUserById(w http.ResponseWriter, r *http.Request) {
	// Validate GET HTTP method
	// Add error statement in default case

	// Read & Unmarshall Users array from filePath
	// Loop through users array and get user with matching ID

	// Print found user in the standard ouput

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		log.Fatal("Invalid HTTP request method; Required GET method.")
	}
	readFile, err := os.ReadFile(filePath)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal("Error reading file with users array.")
	}

	usersArray := []User{}
	err = json.Unmarshal(readFile, &usersArray)

	if err != nil {
		log.Fatal("Failed to parse JSON data from users array.")
	}

	idString := r.PathValue("id")

	fmt.Println(idString)
	user, err := getUser(usersArray, idString)

	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		log.Fatal("Failed to get user.")
	}

	fmt.Printf("User retrieved successfully!\nUser: %v", user)
}

func (s *Server) UpdateUserById(w http.ResponseWriter, r *http.Request) {
	// Check method is PUT; else log error statement

	// Parse body using io.readall() then store new user in a new 'User' struct object

	// Get id of updated user and over write their element in the array by the new user

	defer r.Body.Close()

	if contentType := r.Header.Get("content-type"); contentType != "application/json" {
		w.WriteHeader(http.StatusBadRequest)
		log.Fatal("Request of invalid content-type; content-type must be 'application/json'")
	}

	data, err := io.ReadAll(r.Body)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal("Error reading request body.")
	}

	var newUser User 
	var usersArray []User

	err = json.Unmarshal(data, &newUser)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Fatal("Error parsing JSON of request body.")
	}

	idString := r.PathValue("id")

	fileData, err := os.ReadFile(filePath)

	if err != nil {
		usersArray = []User{}
	} else {
		err = json.Unmarshal(fileData, &usersArray)

		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			log.Fatal("Error while parsing request body JSON.")
		}
	}

	found := false
	for i := 0; i < len(usersArray); i++ {
		currentUser := usersArray[i]

		if currentUser.Id == idString {
			usersArray[i] = newUser
			found = true
			break
		} 
	}

	if !found {
		newUser.Id = idString
		usersArray = append(usersArray, newUser)
	}

	newArrJSON, err := json.MarshalIndent(usersArray, "", "  ")

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal("Error while marshalling new users array to JSON.")
	}

	err = os.WriteFile(filePath, newArrJSON, 0644)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal("Error while writing to new users array file.")
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Successfully updated user with ID: %s", idString)
	log.Printf("Updated user successfully for ID: %s", idString)
}

func (s *Server) DeleteUserById(w http.ResponseWriter, r *http.Request) {
	var Users []User
	idString := r.PathValue("id")

	fileData, err := os.ReadFile(filePath)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal("Error while retrieving users array from file.")
	}

	err = json.Unmarshal(fileData, &Users)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Fatal("Error while parsing request body JSON.")
	}

	found := false
	for i := 0; i < len(Users); i++ {
		currentUser := Users[i]

		if currentUser.Id == idString {
			Users = slices.Delete(Users, i, i + 1)
			found = true
			break
		} 
	}

	if !found {
		w.WriteHeader(http.StatusNotFound)
		log.Fatalf("User with Id '%v' not found in users array.", idString)
	}

	newArrJSON, err := json.MarshalIndent(Users, "", "  ")

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal("Error while marshalling new users array to JSON.")
	}

	err = os.WriteFile(filePath, newArrJSON, 0644)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal("Error while writing to new users array file.")
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Successfully deleted user with ID: %s", idString)

}

func getUser(a []User, id string) (User, error) {
	for i := range a {
		val := a[i]

		if val.Id == id {
			return val, nil
		}
	}

	fmt.Print("User not found.\n")
	return User{}, nil
}