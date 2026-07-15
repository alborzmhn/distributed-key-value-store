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
)

type PutRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Record struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Version   int    `json:"version"`
	UpdatedBy string `json:"updated_by"`
}

func put(replicaURL string, key string, value string) {
	req := PutRequest{
		Key:   key,
		Value: value,
	}

	sendPost(replicaURL+"/put", req)
}

func replicate(replicaURL string, key string, value string, version int, updatedBy string) {
	record := Record{
		Key:       key,
		Value:     value,
		Version:   version,
		UpdatedBy: updatedBy,
	}

	sendPost(replicaURL+"/replicate", record)
}

func sendPost(url string, payload interface{}) {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Fatalf("could not marshal request: %v", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("POST request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Println("Status:", resp.Status)
	fmt.Println(string(body))
}

func get(replicaURL string, key string) {
	resp, err := http.Get(replicaURL + "/get?key=" + key)
	if err != nil {
		log.Fatalf("GET request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Println("Status:", resp.Status)
	fmt.Println(string(body))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage:")
		fmt.Println("  go run client/main.go put --replica http://localhost:8001 --key x --value 10")
		fmt.Println("  go run client/main.go get --replica http://localhost:8002 --key x")
		fmt.Println("  go run client/main.go replicate --replica http://localhost:8003 --key x --value 20 --version 1 --updated_by replica2")
		return
	}

	command := os.Args[1]

	putCmd := flag.NewFlagSet("put", flag.ExitOnError)
	getCmd := flag.NewFlagSet("get", flag.ExitOnError)
	replicateCmd := flag.NewFlagSet("replicate", flag.ExitOnError)

	putReplica := putCmd.String("replica", "", "replica URL")
	putKey := putCmd.String("key", "", "key")
	putValue := putCmd.String("value", "", "value")

	getReplica := getCmd.String("replica", "", "replica URL")
	getKey := getCmd.String("key", "", "key")

	repReplica := replicateCmd.String("replica", "", "replica URL")
	repKey := replicateCmd.String("key", "", "key")
	repValue := replicateCmd.String("value", "", "value")
	repVersion := replicateCmd.Int("version", 1, "version")
	repUpdatedBy := replicateCmd.String("updated_by", "", "updated_by")

	switch command {
	case "put":
		putCmd.Parse(os.Args[2:])

		if *putReplica == "" || *putKey == "" || *putValue == "" {
			log.Fatal("replica, key, and value are required for PUT")
		}

		put(*putReplica, *putKey, *putValue)

	case "get":
		getCmd.Parse(os.Args[2:])

		if *getReplica == "" || *getKey == "" {
			log.Fatal("replica and key are required for GET")
		}

		get(*getReplica, *getKey)

	case "replicate":
		replicateCmd.Parse(os.Args[2:])

		if *repReplica == "" || *repKey == "" || *repValue == "" || *repUpdatedBy == "" {
			log.Fatal("replica, key, value, version, and updated_by are required for replicate")
		}

		replicate(*repReplica, *repKey, *repValue, *repVersion, *repUpdatedBy)

	default:
		fmt.Println("unknown command:", command)
	}
}