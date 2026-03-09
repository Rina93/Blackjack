package main

import (
	"encoding/json"
	"log"
	"net/http"
)

var game *Game

func main() {
	game = NewGame()

	http.HandleFunc("/", serveHTML)
	http.HandleFunc("/start", startGame)
	http.HandleFunc("/hit", takeCard)
	http.HandleFunc("/stand", stopGame)
	http.HandleFunc("/state", getState)

	log.Println("Сервер запущен на http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}

func serveHTML(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "только GET", http.StatusMethodNotAllowed)
		return
	}
	http.ServeFile(w, r, "index.html")
}

func startGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "только POST", http.StatusMethodNotAllowed)
		return
	}

	game.Start()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game.GetState())
}

func takeCard(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "только POST", http.StatusMethodNotAllowed)
		return
	}

	game.PlayerTake()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game.GetState())
}

func stopGame(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "только POST", http.StatusMethodNotAllowed)
		return
	}

	game.PlayerStop()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game.GetState())
}

func getState(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "только GET", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game.GetState())
}
