package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"

	"github.com/gorilla/mux"
)

type Movie struct {
	id       int       `json:"id"`
	name     string    `json:"name"`
	isbn     string    `json: "isbn"`
	title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	firstName string `json:"first_name"`
	lastName  string `json:"last_name`
}

var movies []Movie

func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)

}

func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for _, it := range movies {
		if it.id == params["id"] {
			json.NewEncoder(w).Encode(it)
			return
		}
	}

}

func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for ind, it := range movies {
		if it.id == params["id"] {
			movies = append(movies[:ind], movies[ind+1:]...)
		}
	}
	json.NewEncoder(w).Encode(movies)

}

func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "appplication/json")
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)
	movie.id = rand.Intn(10000000)
	movies = append(movies, movie)
	json.NewEncoder(w).Encode(movie)

}

func updateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for ind, it := range movies {
		if it.id == params["id"] {
			movies = append(movies[:ind], movies[ind+1:]...)
			var movie Movie
			_ = json.NewDecoder(r.Body).Decode(&movie)
			movie.id = params["id"]
			movies = append(movies, movie)
			json.NewEncoder(w).Encode(movie)
			return
		}
	}
}

func main() {
	fmt.Println("Hello, World!")
	movies = append(movies, Movie{id: 1, isbn: "438-234-234", title: "Movie One", Director: &Director{firstName: "John", lastName: "Doe"}})
	movies = append(movies, Movie{id: 2, isbn: "438-234-235", title: "Movie Two", Director: &Director{firstName: "Jane", lastName: "Doe"}})
	movies = append(movies, Movie{id: 3, isbn: "438-234-236", title: "Movie Three", Director: &Director{firstName: "Jim", lastName: "Beam"}})

	r := mux.NewRouter()
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Println("Starting server at :8000")
	log.Fatal(http.ListenAndServe(":8000", r))
}
