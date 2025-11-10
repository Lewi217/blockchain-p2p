package api

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func (s *APIServer) SetupRouter() *mux.Router {
	router := mux.NewRouter()
	
	router.Use(loggingMiddleware)
	router.Use(corsMiddleware)
	
	router.HandleFunc("/health", s.HealthCheck).Methods("GET")
	
	router.HandleFunc("/blockchain", s.GetBlockchain).Methods("GET")
	router.HandleFunc("/blockchain/latest", s.GetLatestBlock).Methods("GET")
	router.HandleFunc("/blockchain/validate", s.ValidateBlockchain).Methods("GET")
	router.HandleFunc("/blockchain/stats", s.GetStats).Methods("GET")
	
	router.HandleFunc("/blocks/{index}", s.GetBlockByIndex).Methods("GET")
	
	router.HandleFunc("/mine", s.MineBlock).Methods("POST")
	
	router.HandleFunc("/peers", s.GetPeers).Methods("GET")
	router.HandleFunc("/peers/connect", s.ConnectToPeer).Methods("POST")
	router.HandleFunc("/node/info", s.GetNodeInfo).Methods("GET")
	
	return router
}

func (s *APIServer) Start(port string) error {
	router := s.SetupRouter()
	
	log.Printf("🚀 Starting API server on port %s", port)
	log.Printf("📡 API Endpoints:")
	log.Printf("   GET  http://localhost:%s/health", port)
	log.Printf("   GET  http://localhost:%s/blockchain", port)
	log.Printf("   GET  http://localhost:%s/blockchain/latest", port)
	log.Printf("   GET  http://localhost:%s/blockchain/validate", port)
	log.Printf("   GET  http://localhost:%s/blockchain/stats", port)
	log.Printf("   GET  http://localhost:%s/blocks/{index}", port)
	log.Printf("   POST http://localhost:%s/mine", port)
	log.Printf("\n✨ Ready to accept requests!\n")
	
	return http.ListenAndServe(":"+port, router)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📨 %s %s", r.Method, r.RequestURI)
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}