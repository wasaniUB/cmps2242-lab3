package main

import (
	"net/http"
	"time"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API\n"))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running\n"))
}

func about(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Wasani Castillo\n"))
}

// temps is time in french.
func temps(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().String()
	w.Write([]byte(currentTime))
}

func anthemJamaica(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Eternal Father, bless our land\n" +
		"Guard us with Thy mighty hand\n" +
		"Keep us free from evil powers\n" +
		"Be our light through countless hours\n" +
		"To our leaders, Great Defender\n" +
		"Grant true wisdom from above\n" +
		"Justice, truth be ours forever\n" +
		"Jamaica, land we love.\n" +
		"Jamaica, Jamaica, Jamaica land we love.\n" +
		"Teach us true respect for all\n" +
		"Stir response to duty's call\n" +
		"Strengthen us the weak to cherish\n" +
		"Give us vision lest we perish\n" +
		"Knowledge send us, Heavenly Father\n" +
		"Grant true wisdom from above\n" +
		"Justice, truth be ours forever\n" +
		"Jamaica, land we love.\n" +
		"Jamaica, Jamaica, Jamaica land we love.\n"))
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", home)
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/about", about)
	mux.HandleFunc("/time", temps)
	mux.HandleFunc("/anthem", anthemJamaica)

	http.ListenAndServe(":4000", mux)

}
