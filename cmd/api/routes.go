package main

import(
	"net/http"
)

func (app *application) routes() (*http.ServeMux, error){
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/healthcheck", app.healthcheckHandler)
	mux.HandleFunc("GET /v1/info", app.infoHandler)
	return mux, nil
}