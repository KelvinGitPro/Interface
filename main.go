package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

// Shared state for last result and last status
type AppState struct {
	sync.RWMutex
	LastResult string
	LastStatus int
	LastMode   string // "decode" or "encode"
}

var state = &AppState{}

var tpl *template.Template

func init() {
	var err error
	tpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("error loading templates: %v", err)
	}
}

func main() {
	// Static files (CSS)
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/decoder", handleDecoder)

	// Start server (port from env PORT or default 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting art-interface server on :%s ...", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// GET /
func handleIndex(w http.ResponseWriter, r *http.Request) {
	// Only accept GET here
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	state.RLock()
	data := map[string]interface{}{
		"LastResult": state.LastResult,
		"LastStatus": state.LastStatus,
		"LastMode":   state.LastMode,
	}
	state.RUnlock()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK) // OK
	if err := tpl.Execute(w, data); err != nil {
		log.Printf("template exec error: %v", err)
	}
}

// POST /decoder
// Accepts form fields:
// - text (the encoded string or plain art)
// - mode (decode | encode)
func handleDecoder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form (support large body sizes by default form limits are fine)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	text := r.PostFormValue("text")
	mode := r.PostFormValue("mode")
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "decode" && mode != "encode" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Empty text -> treat as bad request
	if strings.TrimSpace(text) == "" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	switch mode {
	case "decode":
		out, err := decodeString(text)
		if err != nil {
			// Bad Request for malformed query string
			state.Lock()
			state.LastResult = ""
			state.LastStatus = http.StatusBadRequest
			state.LastMode = "decode"
			state.Unlock()

			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		// Success: Accepted
		state.Lock()
		state.LastResult = out
		state.LastStatus = http.StatusAccepted
		state.LastMode = "decode"
		state.Unlock()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusAccepted) // 202 Accepted
		// Show the index page but with updated result and status
		data := map[string]interface{}{
			"LastResult": out,
			"LastStatus": http.StatusAccepted,
			"LastMode":   "decode",
		}
		if err := tpl.Execute(w, data); err != nil {
			log.Printf("template exec error: %v", err)
		}
		return

	case "encode":
		out := encodeString(text)
		// We consider encoding always valid (it won't return malformed)
		state.Lock()
		state.LastResult = out
		state.LastStatus = http.StatusAccepted
		state.LastMode = "encode"
		state.Unlock()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusAccepted) // 202 Accepted
		data := map[string]interface{}{
			"LastResult": out,
			"LastStatus": http.StatusAccepted,
			"LastMode":   "encode",
		}
		if err := tpl.Execute(w, data); err != nil {
			log.Printf("template exec error: %v", err)
		}
		return
	}
}


