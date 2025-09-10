package main

import (
	"fmt"
	"log"
	"net/http"

	"sovereignid/internal/handlers"
)

func main() {
	http.HandleFunc("/oauth2/authorize", handlers.Authorize)
	http.HandleFunc("/oauth2/token", handlers.Token)
	http.HandleFunc("/oauth2/userinfo", handlers.UserInfo)
	http.HandleFunc("/login", handlers.LoginPage)
	http.HandleFunc("/login/submit", handlers.LoginSubmit)

	fmt.Println("Auth server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}