package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type Film struct {
	Title    string
	Director string
}

var films = []Film{
	{Title: "The Godfather", Director: "Francis Ford Coppola"},
	{Title: "Blade Runner", Director: "Ridley Scott"},
	{Title: "The Thing", Director: "John Carpenter"},
}

func renderHome(w http.ResponseWriter, r *http.Request) {
	log.Print("Get req recivied")
	tmpl := template.Must(template.ParseFiles("index.html"))
	tmpl.Execute(w, map[string][]Film{"Films": films})
}

func addFilm(w http.ResponseWriter, r *http.Request) {

	log.Print("POST req")
	title := r.PostFormValue("title")
	director := r.PostFormValue("director")

	// return only the snippet HTML (HTMX swaps into DOM)
	tmpl := template.Must(template.ParseFiles("index.html"))

	tmpl.ExecuteTemplate(w, "films-list-element", Film{Title: title, Director: director})

}
func main() {
	fmt.Println("welcome to go + htmx")

	http.HandleFunc("/", renderHome)
	http.HandleFunc("/add-film/", addFilm)

	log.Fatal(http.ListenAndServe(":8000", nil))

}
