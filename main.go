package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	muxtrace "github.com/DataDog/dd-trace-go/contrib/gorilla/mux/v2"
	"github.com/DataDog/dd-trace-go/v2/ddtrace/tracer"
)

func ProductsHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Products Page"))
}
func ArticlesHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Articles Page"))
}

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[%s] %s %s from %s", r.Method, r.RequestURI, r.Proto, r.RemoteAddr)
		next.ServeHTTP(w, r)
		log.Printf("Completed in %v", time.Since(start))
	})
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"message": "Hello from Mux GET API!"}`)
}

type HelloRequest struct {
	Name string `json:"name"`
}

func homePostHandler(w http.ResponseWriter, r *http.Request) {
	var req HelloRequest

	// Decode body JSON
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Name == "" {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"message": fmt.Sprintf("Hello, %s!", req.Name),
	}

	json.NewEncoder(w).Encode(response)
}

// | Jenis Response  | Header Content-Type                      | Contoh Isi                 |
// | --------------- | ---------------------------------------- | -------------------------- |
// | **Plain Text**  | `text/plain` (default jika tidak di-set) | `Ini teks biasa`           |
// | **JSON**        | `application/json`                       | `{"message": "Hello"}`     |
// | **HTML**        | `text/html`                              | `<h1>Hello, World!</h1>`   |
// | **XML**         | `application/xml`                        | `<message>Hello</message>` |
// | **File/Binary** | `application/octet-stream` / lainnya     | File PDF, gambar, dll      |

// | Cara                          | Contoh                                   |
// | ----------------------------- | ---------------------------------------- |
// | `w.Write([]byte(...))`        | Langsung tulis data (umumnya plain text) |
// | `fmt.Fprint(w, ...)`          | Sama seperti `w.Write`                   |
// | `json.NewEncoder(w).Encode()` | Serialize data ke JSON                   |
// | `http.Error(w, msg, code)`    | Kirim error + status code                |
// | `http.ServeFile(...)`         | Kirim file ke client                     |

func main() {
	tracer.Start()
	defer tracer.Stop()

	r := muxtrace.NewRouter(muxtrace.WithService("netrow.prime.imam"))

	// Home route direct langsung
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Ini Home!"))
	})

	// products dan articles route menggunakan handler function biasa
	r.HandleFunc("/products", ProductsHandler)
	r.HandleFunc("/articles", ArticlesHandler)

	// API route GET and POST
	r.HandleFunc("/api/hello", homePostHandler).Methods("POST")
	r.HandleFunc("/api/hello", homeHandler).Methods("GET")

	r.Use(logger)

	fmt.Println("Server is starting at port 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
