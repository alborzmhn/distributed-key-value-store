package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Config struct {
	ID      string   `json:"id"`
Address string   `json:"address"`
	Peers   []string `json:"peers"`
}

type Record struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Version   int    `json:"version"`
	UpdatedBy string `json:"updated_by"`
}

type PutRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ReplicationResponse struct {
	Status  string `json:"status"`
	Replica string `json:"replica"`
	Applied bool   `json:"applied"`
	Reason  string `json:"reason"`
}

type Replica struct {
	config Config
	mode   string
	delay  int
	store  map[string]Record
	mutex  sync.RWMutex
}

func loadConfig(path string) Config {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Could not open config file: %v", err)
	}
	defer file.Close()

	var config Config
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		log.Fatalf("Could not decode config file: %v", err)
	}

	return config
}

func NewReplica(config Config, mode string, delay int) *Replica {
	return &Replica{
		config: config,
		mode:   mode,
		delay:  delay,
		store:  make(map[string]Record),
	}
}

func (r *Replica) getHandler(w http.ResponseWriter, req *http.Request) {
	key := req.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}

	r.mutex.RLock()
	record, exists := r.store[key]
	r.mutex.RUnlock()

	if !exists {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(record)
}

func (r *Replica) putHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	var putReq PutRequest
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "could not read body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &putReq); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if putReq.Key == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}

	record := r.createLocalRecord(putReq.Key, putReq.Value)

	if r.mode == "eventual" {
		r.handleEventualPut(w, record)
		return
	}

	if r.mode == "strong" {
		r.handleStrongPut(w, record)
		return
	}

	http.Error(w, "invalid consistency mode", http.StatusBadRequest)
}

func (r *Replica) createLocalRecord(key string, value string) Record {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	current, exists := r.store[key]

	newVersion := 1
	if exists {
		newVersion = current.Version + 1
	}

	record := Record{
		Key:       key,
		Value:     value,
		Version:   newVersion,
		UpdatedBy: r.config.ID,
	}

	r.store[key] = record

	log.Printf("[%s] saved locally: %s = %s version=%d updated_by=%s\n",
		r.config.ID, key, value, record.Version, record.UpdatedBy)

	return record
}

func (r *Replica) handleEventualPut(w http.ResponseWriter, record Record) {
	go r.replicateToPeers(record)

	response := map[string]interface{}{
		"status":  "OK",
		"mode":    "eventual",
		"replica": r.config.ID,
		"message": "value saved locally and replication started asynchronously",
		"record":  record,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (r *Replica) handleStrongPut(w http.ResponseWriter, record Record) {
	successCount := 1

	acks := r.replicateToPeersSync(record)
	successCount += acks

	if successCount >= 2 {
		response := map[string]interface{}{
			"status":          "OK",
			"mode":            "strong",
			"replica":         r.config.ID,
			"updatedReplicas": successCount,
			"message":         "value saved on majority of replicas",
			"record":          record,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	r.rollback(record.Key, record.Version, record.UpdatedBy)

	http.Error(w, "PUT failed: majority of replicas not available", http.StatusServiceUnavailable)
}

func (r *Replica) rollback(key string, version int, updatedBy string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	current, exists := r.store[key]
	if exists && current.Version == version && current.UpdatedBy == updatedBy {
		delete(r.store, key)
		log.Printf("[%s] rollback: removed key=%s version=%d\n", r.config.ID, key, version)
	}
}

func (r *Replica) replicateHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	var incoming Record
	if err := json.NewDecoder(req.Body).Decode(&incoming); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	applied, reason := r.applyIncomingRecord(incoming)

	response := ReplicationResponse{
		Status:  "ACK",
		Replica: r.config.ID,
		Applied: applied,
		Reason:  reason,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (r *Replica) applyIncomingRecord(incoming Record) (bool, string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	current, exists := r.store[incoming.Key]

	if !exists {
		r.store[incoming.Key] = incoming
		log.Printf("[%s] accepted new key from %s: %s=%s version=%d\n",
			r.config.ID, incoming.UpdatedBy, incoming.Key, incoming.Value, incoming.Version)
		return true, "new key accepted"
	}

	if incoming.Version > current.Version {
		r.store[incoming.Key] = incoming
		log.Printf("[%s] accepted newer version from %s: %s=%s version=%d\n",
			r.config.ID, incoming.UpdatedBy, incoming.Key, incoming.Value, incoming.Version)
		return true, "newer version accepted"
	}

	if incoming.Version < current.Version {
		log.Printf("[%s] rejected older version from %s: incoming=%d current=%d\n",
			r.config.ID, incoming.UpdatedBy, incoming.Version, current.Version)
		return false, "older version rejected"
	}

	if incoming.Value == current.Value {
		return false, "same version and same value ignored"
	}

	if incoming.UpdatedBy > current.UpdatedBy {
		r.store[incoming.Key] = incoming
		log.Printf("[%s] conflict resolved: incoming from %s wins over %s for key=%s\n",
			r.config.ID, incoming.UpdatedBy, current.UpdatedBy, incoming.Key)
		return true, "conflict resolved: larger replica ID wins"
	}

	log.Printf("[%s] conflict resolved: current from %s wins over incoming from %s for key=%s\n",
		r.config.ID, current.UpdatedBy, incoming.UpdatedBy, incoming.Key)

	return false, "conflict resolved: current replica ID wins"
}

func (r *Replica) replicateToPeers(record Record) {
	if r.delay > 0 {
		time.Sleep(time.Duration(r.delay) * time.Millisecond)
	}

	for _, peer := range r.config.Peers {
		go func(peerURL string) {
			applied, err := sendReplication(peerURL, record)
			if err != nil {
				log.Printf("[%s] failed to replicate to %s: %v\n", r.config.ID, peerURL, err)
				return
			}

			log.Printf("[%s] replicated %s=%s version=%d to %s applied=%v\n",
				r.config.ID, record.Key, record.Value, record.Version, peerURL, applied)
		}(peer)
	}
}

func (r *Replica) replicateToPeersSync(record Record) int {
	ackCount := 0

	for _, peer := range r.config.Peers {
		applied, err := sendReplication(peer, record)

		if err != nil {
			log.Printf("[%s] failed to replicate to %s: %v\n", r.config.ID, peer, err)
			continue
		}

		if applied {
			ackCount++
			log.Printf("[%s] got applied ACK from %s\n", r.config.ID, peer)
		}
	}

	return ackCount
}

func sendReplication(peerURL string, record Record) (bool, error) {
	jsonData, err := json.Marshal(record)
	if err != nil {
		return false, err
	}

	client := http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Post(peerURL+"/replicate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("replica returned status %d", resp.StatusCode)
	}

	var replicationResp ReplicationResponse
	if err := json.NewDecoder(resp.Body).Decode(&replicationResp); err != nil {
		return false, err
	}

	return replicationResp.Applied, nil
}

func main() {
	configPath := flag.String("config", "", "path to replica config file")
	mode := flag.String("mode", "eventual", "consistency mode: eventual or strong")
	delay := flag.Int("delay", 0, "artificial replication delay in milliseconds")
	flag.Parse()

	if *configPath == "" {
		log.Fatal("config path is required")
	}

	config := loadConfig(*configPath)
	replica := NewReplica(config, *mode, *delay)

	http.HandleFunc("/get", replica.getHandler)
	http.HandleFunc("/put", replica.putHandler)
	http.HandleFunc("/replicate", replica.replicateHandler)

	log.Printf("Starting %s on %s with mode=%s delay=%dms\n",
		config.ID, config.Address, *mode, *delay)

	err := http.ListenAndServe(config.Address, nil)
	if err != nil {
		log.Fatalf("server failed: %v", err)
	}
}