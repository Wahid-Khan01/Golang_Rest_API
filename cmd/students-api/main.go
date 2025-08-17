package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Wahid-Khan01/Golang_Rest_API/internal/config"
)

func main() {
	//load config
	cfg := config.MustLoad()
	//db setup
	//setup router
	router := http.NewServeMux()
	// Serve Mux ko bahot acche se explain kiya hai explaination/servemux file me

	router.HandleFunc("GET /", func (w http.ResponseWriter, r *http.Request)  {
		w.Write([]byte("Welcome to the student api"))
	})
	// iss line ko acche se explain karega file explaination/HandleFunc me



	//setup server
	server := http.Server{
		Addr: cfg.Addr,
		Handler: router,
	}
	fmt.Printf("Server Started Successfully at: %s", cfg.HttpServer.Addr)
	//isko pehle likh rahe hai qki server.ListenAndServe() blocking hai ussey aagey jaayega nahi isiliye pehle print kar rahe hai
	err := server.ListenAndServe()
	if err!=nil {
		log.Fatal("failed to start server")
	} 
}


// run karne ka command k sath flag bhejna hoga hame
// go run file-path -config config/local.yaml  agar flag nahi denge toh likh k aayega ki config path is not set and exit hoga or yeh kaam hamarey MustLoad function se hoga