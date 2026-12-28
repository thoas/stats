package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-martini/martini"
	"github.com/thoas/stats"
)

func main() {
	middleware := stats.New()

	m := martini.Classic()
	m.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{\"hello\": \"world\"}"))
	})
	m.Get("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		stats := middleware.Data()

		b, _ := json.Marshal(stats)

		w.Write(b)
	})

	m.Use(func(c martini.Context, w http.ResponseWriter, r *http.Request) {
		beginning := time.Now()

		c.Next()

		writer := w.(martini.ResponseWriter)
		middleware.End(beginning, stats.WithStatusCode(writer.Status()), stats.WithSize(writer.Size()))
	})
	m.Run()
}
