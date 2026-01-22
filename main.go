package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"mobile-sni-agent/sni"
)

func scanHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req sni.ScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	timeout := time.Duration(req.TimeoutMs) * time.Millisecond
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	result := sni.Check(req.IP, req.SNI, timeout)

	resp := sni.ScanResponse{
		OK:        result.OK,
		LatencyMs: result.LatencyMs,
		Error:     result.Error,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}



func main() {
	http.HandleFunc("/scan", scanHandler)

	log.Println("📡 Mobile SNI Agent listening on :3000")

	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}

