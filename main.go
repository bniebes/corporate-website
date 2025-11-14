package main

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

const (
	DefaultPort   = 30123
	DefaultRegion = "Unknown"
	IndexTemplate = "index.gohtml"
)

type IndexData struct {
	Region string
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		msg := "Could not get port from environment variable PORT, using default port!"
		log.Warn(msg, slog.Int("port", DefaultPort))
		port = DefaultPort
	}

	region := os.Getenv("REGION")
	if region == "" {
		region = DefaultRegion
	}

	log.Info("Environment Variables", slog.Int("port", port), slog.String("region", region))

	indexTemplate, err := template.ParseFiles(IndexTemplate)
	if err != nil {
		log.Error("Could not parse template", slog.String("template", IndexTemplate), slog.Any("error", err))
		return
	}

	http.HandleFunc("/", func(writer http.ResponseWriter, req *http.Request) {
		if err := indexTemplate.Execute(writer, IndexData{Region: region}); err != nil {
			log.Error("Could not execute template", slog.String("template", IndexTemplate), slog.Any("error", err))
			http.Error(writer, err.Error(), http.StatusInternalServerError)
		}
	})

	address := fmt.Sprintf(":%d", port)
	log.Info("Start listening", slog.String("address", address))
	if err := http.ListenAndServe(address, nil); err != nil {
		log.Error("Server error")
	}
}
