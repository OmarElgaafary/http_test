package main

import (
	"app/http/server"
	"log"
	"net/http"
	"time"
)


func main() {

	servermux := http.NewServeMux()

	s := &http.Server{
		Addr: ":3000",
		Handler: servermux,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	routes := server.Server{}


	servermux.HandleFunc("POST /user/", routes.CreateUser)	
	servermux.HandleFunc("GET /user/{id}", routes.GetUserById)
	servermux.HandleFunc("PUT /user/{id}", routes.UpdateUserById)
	servermux.HandleFunc("DELETE /user/{id}", routes.DeleteUserById)
	



	log.Fatal(s.ListenAndServe())
}