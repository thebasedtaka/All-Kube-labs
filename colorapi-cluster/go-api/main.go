package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ColorDocument struct {
	Key   string `bson:"_id" json:"key"`
	Color string `bson:"color" json:"color"`
}
type ErrorResponse struct{ Error string `json:"error"` }

var (
	client     *mongo.Client
	collection *mongo.Collection
)

// Prometheus metrics
var (
	httpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
)

func init() {
	prometheus.MustRegister(httpRequests)
}

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "colordb"
	}
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "mongodb-svc"
	}
	collName := os.Getenv("COLLECTION_NAME")
	if collName == "" {
		collName = "colors"
	}

	if dbUser == "" || dbPass == "" {
		log.Fatal("DB_USER and DB_PASSWORD are required")
	}

	escapedUser := url.QueryEscape(dbUser)
	escapedPass := url.QueryEscape(dbPass)

	uri := fmt.Sprintf("mongodb://%s:%s@%s:27017/%s?authSource=%s",
		escapedUser, escapedPass, dbHost, dbName, dbName)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("MongoDB connection error: %v", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping error: %v", err)
	}
	collection = client.Database(dbName).Collection(collName)
	log.Printf("Connected to MongoDB (db=%s, coll=%s)", dbName, collName)

	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Prometheus metrics
	r.Handle("/metrics", promhttp.Handler())

	// HTML UI (root path)
	r.HandleFunc("/", serveUI)

	// API endpoints (unchanged)
	r.HandleFunc("/api/color/{key}", getColor).Methods(http.MethodGet)
	r.HandleFunc("/api/color/{key}", upsertColor).Methods(http.MethodPost)
	r.HandleFunc("/api/color/{key}", deleteColor).Methods(http.MethodDelete)
	r.HandleFunc("/api/color", listColors).Methods(http.MethodGet)
	r.HandleFunc("/api", getColorByQuery).Methods(http.MethodGet)

	// Wrap with logging middleware
	handler := loggingMiddleware(r)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	go func() {
		log.Println("API server listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("Shutting down...")
	ctxShutdown, _ := context.WithTimeout(context.Background(), 5*time.Second)
	srv.Shutdown(ctxShutdown)
	client.Disconnect(ctxShutdown)
}

// --- Handlers (existing ones unchanged, but we add metrics) ---

func getColor(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	var doc ColorDocument
	err := collection.FindOne(r.Context(), bson.M{"_id": key}).Decode(&doc)
	if err == mongo.ErrNoDocuments {
		httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "404").Inc()
		respondError(w, http.StatusNotFound, "color not found")
		return
	}
	if err != nil {
		httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "500").Inc()
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "200").Inc()
	respondJSON(w, http.StatusOK, doc)
}

func upsertColor(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	var req struct{ Color string `json:"color"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Color == "" {
		httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "400").Inc()
		respondError(w, http.StatusBadRequest, "invalid or missing color")
		return
	}
	doc := ColorDocument{Key: key, Color: req.Color}
	opts := options.Update().SetUpsert(true)
	_, err := collection.UpdateOne(r.Context(), bson.M{"_id": key}, bson.M{"$set": doc}, opts)
	if err != nil {
		httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "500").Inc()
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "200").Inc()
	respondJSON(w, http.StatusOK, doc)
}

func deleteColor(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	res, err := collection.DeleteOne(r.Context(), bson.M{"_id": key})
	if err != nil {
		httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "500").Inc()
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	if res.DeletedCount == 0 {
		httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "404").Inc()
		respondError(w, http.StatusNotFound, "color not found")
		return
	}
	httpRequests.WithLabelValues(r.Method, "/api/color/{key}", "204").Inc()
	w.WriteHeader(http.StatusNoContent)
}

func listColors(w http.ResponseWriter, r *http.Request) {
	cursor, err := collection.Find(r.Context(), bson.M{})
	if err != nil {
		httpRequests.WithLabelValues(r.Method, "/api/color", "500").Inc()
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer cursor.Close(r.Context())
	colors := make(map[string]string)
	for cursor.Next(r.Context()) {
		var doc ColorDocument
		if cursor.Decode(&doc) == nil {
			colors[doc.Key] = doc.Color
		}
	}
	httpRequests.WithLabelValues(r.Method, "/api/color", "200").Inc()
	respondJSON(w, http.StatusOK, colors)
}

func getColorByQuery(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("colorKey")
	if key == "" {
		httpRequests.WithLabelValues(r.Method, "/api", "400").Inc()
		respondError(w, http.StatusBadRequest, "missing colorKey")
		return
	}
	var doc ColorDocument
	err := collection.FindOne(r.Context(), bson.M{"_id": key}).Decode(&doc)
	if err == mongo.ErrNoDocuments {
		httpRequests.WithLabelValues(r.Method, "/api", "404").Inc()
		respondError(w, http.StatusNotFound, "color not found")
		return
	}
	if err != nil {
		httpRequests.WithLabelValues(r.Method, "/api", "500").Inc()
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	httpRequests.WithLabelValues(r.Method, "/api", "200").Inc()
	hostname, _ := os.Hostname()
	respondJSON(w, http.StatusOK, map[string]string{"color": doc.Color, "hostname": hostname})
}

// --- HTML UI Handler ---
func serveUI(w http.ResponseWriter, r *http.Request) {
	// Fetch all colors
	cursor, err := collection.Find(r.Context(), bson.M{})
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer cursor.Close(r.Context())
	colors := make(map[string]string)
	for cursor.Next(r.Context()) {
		var doc ColorDocument
		if cursor.Decode(&doc) == nil {
			colors[doc.Key] = doc.Color
		}
	}

	// HTML template
	const tmpl = `
<!DOCTYPE html>
<html>
<head>
	<title>Color API Tester</title>
	<style>
		body { font-family: sans-serif; margin: 2em; }
		table { border-collapse: collapse; margin: 1em 0; }
		th, td { border: 1px solid #ccc; padding: 0.5em 1em; }
		th { background: #f0f0f0; }
		form { margin: 0.5em 0; }
		input, button { padding: 0.3em 0.6em; }
	</style>
</head>
<body>
	<h1>Color API</h1>
	<h2>All Colors</h2>
	<table>
		<tr><th>Key</th><th>Color</th></tr>
		{{range $key, $color := .}}
		<tr><td>{{$key}}</td><td style="background:{{$color}};">{{$color}}</td></tr>
		{{else}}
		<tr><td colspan="2">No colors stored.</td></tr>
		{{end}}
	</table>

	<h2>Insert / Update</h2>
	<form action="/api/color/" method="post" onsubmit="event.preventDefault(); postColor();">
		Key: <input type="text" id="key" placeholder="e.g., red" required>
		Color: <input type="text" id="color" placeholder="#FF0000" required>
		<button type="submit">Save</button>
	</form>

	<h2>Get by key</h2>
	<form onsubmit="event.preventDefault(); getColor();">
		Key: <input type="text" id="getKey" placeholder="e.g., red">
		<button type="submit">Get</button>
	</form>
	<div id="result"></div>

	<script>
		async function postColor() {
			const key = document.getElementById('key').value;
			const color = document.getElementById('color').value;
			const resp = await fetch('/api/color/' + key, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ color })
			});
			const data = await resp.json();
			document.getElementById('result').innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
			location.reload();
		}
		async function getColor() {
			const key = document.getElementById('getKey').value;
			const resp = await fetch('/api/color/' + key);
			const data = await resp.json();
			document.getElementById('result').innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
		}
	</script>
</body>
</html>`

	t := template.Must(template.New("ui").Parse(tmpl))
	t.Execute(w, colors)
}

// --- Helpers (unchanged) ---
func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, ErrorResponse{Error: msg})
}
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}