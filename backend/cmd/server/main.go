package main

import (
	"log"
	"mindvault/internal/handler"
	"mindvault/internal/service"
	"net/http"
)

func main() {
	// 1. Init Dependencies
	llmSvc := service.NewLLMService()
	apiHandler := handler.NewAPIHandler(llmSvc)

	// 2. Setup Router
	mux := http.NewServeMux()

	// Middleware CORS đơn giản để Chrome Extension gọi được
	corsMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == "OPTIONS" {
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	mux.HandleFunc("POST /ask", apiHandler.HandleAsk)
	mux.HandleFunc("GET /next-task", apiHandler.HandleNextTask)

	// 3. Start Server
	log.Println("MindVault Backend running on :8080")
	if err := http.ListenAndServe(":8080", corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
