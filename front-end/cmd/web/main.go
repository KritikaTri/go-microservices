package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
)

//go:embed templates
var templateFS embed.FS

func main() {
	http.HandleFunc("/", render)
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func render(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		http.NotFound(writer, request)
		return
	}
	templates, err := template.ParseFS(templateFS, "templates/*.gohtml")
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	data := struct{ BrokerURL string }{BrokerURL: os.Getenv("BROKER_URL")}
	if err := templates.ExecuteTemplate(writer, "base", data); err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
	}
}