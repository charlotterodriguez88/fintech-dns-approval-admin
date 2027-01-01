package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type ChangeRequest struct {
	Domain     string `json:"domain"`
	Name       string `json:"name"`
	RecordType string `json:"record_type"`
	Content    string `json:"content"`
	Approved   bool   `json:"approved"`
}

func allowChange(r ChangeRequest) bool {
	return r.Approved && r.Domain != "" && r.Name != "" && r.Content != "" &&
		(r.RecordType == "A" || r.RecordType == "AAAA" || r.RecordType == "CNAME" || r.RecordType == "MX" || r.RecordType == "TXT")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		client, err := NewDNSClient()
		if err != nil {
			log.Fatal(err)
		}
		http.HandleFunc("/records", recordHandler(client))
		log.Println("admin UI API listening on http://localhost:8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}
	fmt.Println("run `go run . serve` to start the admin API")
}

func recordHandler(client *DNSClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var input ChangeRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if !allowChange(input) {
			http.Error(w, "approval or DNS fields rejected", http.StatusUnprocessableEntity)
			return
		}
		domain, err := client.DomainGet(input.Domain)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if strings.TrimSpace(domain.ZoneID) == "" {
			http.Error(w, "zone_id missing", http.StatusBadGateway)
			return
		}
		written, err := client.UpsertRecord(RecordRequest{ZoneID: domain.ZoneID, RecordType: input.RecordType, Name: input.Name, Content: input.Content, TTL: 300, Metadata: map[string]any{"source": "fintech-admin", "approved_at": time.Now().UTC().Format(time.RFC3339)}})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		log.Printf("audit dns record upsert domain=%s zone_id=%s record_id=%s", input.Domain, domain.ZoneID, written.RecordID)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"status": "applied", "zone_id": domain.ZoneID, "record_id": written.RecordID})
	}
}
