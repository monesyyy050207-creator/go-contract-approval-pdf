package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
)

type Contract struct{ ID, Tenant, Customer, Status, PDFURL string }
type Store struct {
	sync.Mutex
	contracts map[string]Contract
}
type Envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error map[string]any  `json:"error"`
}

func approveContract(c Contract) (Contract, bool) {
	if c.Status != "draft" {
		return c, false
	}
	c.Status = "approved"
	return c, true
}

func infraiGenerate(apiKey, html string) (string, error) {
	body, _ := json.Marshal(map[string]any{"html": html, "page_size": "A4", "orientation": "portrait", "store": true})
	req, err := http.NewRequest(http.MethodPost, "https://api.infrai.cc/v1/pdf/generate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var env Envelope
	if err := json.NewDecoder(res.Body).Decode(&env); err != nil {
		return "", err
	}
	if !env.OK {
		return "", fmt.Errorf("infrai request rejected: %v", env.Error)
	}
	var data struct {
		URL string `json:"url"`
	}
	_ = json.Unmarshal(env.Data, &data)
	return data.URL, nil
}

func (s *Store) handler(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if r.Method == http.MethodPost && len(parts) == 1 && parts[0] == "contracts" {
		var in struct{ ID, Tenant, Customer string }
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.ID == "" {
			http.Error(w, "invalid contract", 400)
			return
		}
		s.Lock()
		s.contracts[in.ID] = Contract{ID: in.ID, Tenant: in.Tenant, Customer: in.Customer, Status: "draft"}
		s.Unlock()
		writeJSON(w, s.contracts[in.ID])
		return
	}
	if r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "contracts" && parts[2] == "approve" {
		s.Lock()
		c, ok := s.contracts[parts[1]]
		if ok {
			c, _ = approveContract(c)
			s.contracts[c.ID] = c
		}
		s.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		key := os.Getenv("INFRAI_API_KEY")
		if key == "" {
			http.Error(w, "INFRAI_API_KEY is required", 500)
			return
		}
		url, err := infraiGenerate(key, "<h1>Contract "+c.ID+"</h1><p>Tenant: "+c.Tenant+"</p><p>Customer: "+c.Customer+"</p><p>Status: approved</p>")
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		c.PDFURL = url
		s.Lock()
		s.contracts[c.ID] = c
		s.Unlock()
		writeJSON(w, c)
		return
	}
	if r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "contracts" {
		s.Lock()
		c, ok := s.contracts[parts[1]]
		s.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, c)
		return
	}
	http.NotFound(w, r)
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	b, _ := json.Marshal(v)
	_, _ = io.Copy(w, bytes.NewReader(b))
}
func main() {
	s := &Store{contracts: map[string]Contract{}}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	_ = http.ListenAndServe(":"+port, http.HandlerFunc(s.handler))
}
