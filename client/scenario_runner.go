package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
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

var mode string

func postJSON(url string, payload interface{}) (string, time.Duration, int, error) {
	data, _ := json.Marshal(payload)

	start := time.Now()
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	elapsed := time.Since(start)

	if err != nil {
		return "", elapsed, 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return string(body), elapsed, resp.StatusCode, nil
}

func getValue(url string) (string, time.Duration, int, error) {
	start := time.Now()
	resp, err := http.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		return "", elapsed, 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return string(body), elapsed, resp.StatusCode, nil
}

func writeResult(filename string, content string) {
	os.MkdirAll("results", os.ModePerm)

	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		fmt.Println("Error writing result:", err)
	}
}

func resultFile(scenario string) string {
	return fmt.Sprintf("results/%s_%s.txt", scenario, mode)
}

func hasExpectedValue(body string, value string) bool {
	return strings.Contains(body, `"value":"`+value+`"`)
}

func scenario1() {
	var output strings.Builder

	output.WriteString("Scenario 1: Temporary Inconsistency\n")
	output.WriteString("-----------------------------------\n")
	output.WriteString(fmt.Sprintf("Mode: %s\n\n", mode))

	key := fmt.Sprintf("s1_%s_%d", mode, time.Now().UnixMilli())
	value := "10"

	body, putLatency, status, err := postJSON("http://localhost:8001/put", PutRequest{
		Key:   key,
		Value: value,
	})

	output.WriteString(fmt.Sprintf("PUT Status: %d\n", status))
	output.WriteString(fmt.Sprintf("PUT Latency: %d ms\n", putLatency.Milliseconds()))
	output.WriteString(fmt.Sprintf("PUT Error: %v\n", err))
	output.WriteString(fmt.Sprintf("PUT Response: %s\n\n", body))

	body, getLatency, status, err := getValue("http://localhost:8002/get?key=" + key)
	staleReads := 0

	output.WriteString(fmt.Sprintf("Immediate GET Status: %d\n", status))
	output.WriteString(fmt.Sprintf("Immediate GET Latency: %d ms\n", getLatency.Milliseconds()))
	output.WriteString(fmt.Sprintf("Immediate GET Error: %v\n", err))
	output.WriteString(fmt.Sprintf("Immediate GET Response: %s\n\n", body))

	if err != nil || status != 200 || !hasExpectedValue(body, value) {
		staleReads++
	}

	start := time.Now()

	for {
		body, _, status, _ = getValue("http://localhost:8002/get?key=" + key)

		if status == 200 && hasExpectedValue(body, value) {
			break
		}

		staleReads++
		time.Sleep(100 * time.Millisecond)
	}

	convergenceTime := time.Since(start)

	output.WriteString(fmt.Sprintf("Final GET Response: %s\n", body))
	output.WriteString(fmt.Sprintf("Convergence Time: %d ms\n", convergenceTime.Milliseconds()))
	output.WriteString(fmt.Sprintf("Stale Reads: %d\n", staleReads))

	writeResult(resultFile("scenario1"), output.String())
	fmt.Println(output.String())
}

func scenario2() {
	var output strings.Builder

	output.WriteString("Scenario 2: Replica Failure\n")
	output.WriteString("---------------------------\n")
	output.WriteString(fmt.Sprintf("Mode: %s\n\n", mode))

	key := fmt.Sprintf("s2_%s_%d", mode, time.Now().UnixMilli())
	value := "failure_test"

	body, putLatency, status, err := postJSON("http://localhost:8001/put", PutRequest{
		Key:   key,
		Value: value,
	})

	output.WriteString(fmt.Sprintf("PUT Status: %d\n", status))
	output.WriteString(fmt.Sprintf("PUT Latency: %d ms\n", putLatency.Milliseconds()))
	output.WriteString(fmt.Sprintf("PUT Error: %v\n", err))
	output.WriteString(fmt.Sprintf("PUT Response: %s\n", body))
	output.WriteString(fmt.Sprintf("Key: %s\n", key))

	writeResult(resultFile("scenario2"), output.String())
	fmt.Println(output.String())
}

func scenario3() {
	var output strings.Builder

	output.WriteString("Scenario 3: Concurrent Conflict\n")
	output.WriteString("-------------------------------\n")
	output.WriteString(fmt.Sprintf("Mode: %s\n\n", mode))

	key := fmt.Sprintf("s3_%s_%d", mode, time.Now().UnixMilli())

	r1 := Record{
		Key:       key,
		Value:     "100",
		Version:   1,
		UpdatedBy: "replica1",
	}

	r2 := Record{
		Key:       key,
		Value:     "200",
		Version:   1,
		UpdatedBy: "replica2",
	}

	body1, latency1, status1, err1 := postJSON("http://localhost:8003/replicate", r1)
	body2, latency2, status2, err2 := postJSON("http://localhost:8003/replicate", r2)

	finalBody, getLatency, finalStatus, err3 := getValue("http://localhost:8003/get?key=" + key)

	output.WriteString(fmt.Sprintf("First Write Status: %d\n", status1))
	output.WriteString(fmt.Sprintf("First Write Latency: %d ms\n", latency1.Milliseconds()))
	output.WriteString(fmt.Sprintf("First Write Error: %v\n", err1))
	output.WriteString(fmt.Sprintf("First Write Response: %s\n\n", body1))

	output.WriteString(fmt.Sprintf("Second Write Status: %d\n", status2))
	output.WriteString(fmt.Sprintf("Second Write Latency: %d ms\n", latency2.Milliseconds()))
	output.WriteString(fmt.Sprintf("Second Write Error: %v\n", err2))
	output.WriteString(fmt.Sprintf("Second Write Response: %s\n\n", body2))

	output.WriteString(fmt.Sprintf("Final GET Status: %d\n", finalStatus))
	output.WriteString(fmt.Sprintf("Final GET Latency: %d ms\n", getLatency.Milliseconds()))
	output.WriteString(fmt.Sprintf("Final GET Error: %v\n", err3))
	output.WriteString(fmt.Sprintf("Final Value: %s\n", finalBody))
	output.WriteString(fmt.Sprintf("Key: %s\n", key))

	writeResult(resultFile("scenario3"), output.String())
	fmt.Println(output.String())
}

func scenario4() {
	var output strings.Builder

	output.WriteString("Scenario 4: Network Delay Effect\n")
	output.WriteString("--------------------------------\n")
	output.WriteString(fmt.Sprintf("Mode: %s\n\n", mode))

	key := fmt.Sprintf("s4_%s_%d", mode, time.Now().UnixMilli())
	value := "delay_test"

	_, putLatency, status, err := postJSON("http://localhost:8001/put", PutRequest{
		Key:   key,
		Value: value,
	})

	output.WriteString(fmt.Sprintf("PUT Status: %d\n", status))
	output.WriteString(fmt.Sprintf("PUT Latency: %d ms\n", putLatency.Milliseconds()))
	output.WriteString(fmt.Sprintf("PUT Error: %v\n", err))

	start := time.Now()
	staleReads := 0

	for {
		body, _, status, _ := getValue("http://localhost:8002/get?key=" + key)

		if status == 200 && hasExpectedValue(body, value) {
			output.WriteString(fmt.Sprintf("Final GET Response: %s\n", body))
			break
		}

		staleReads++
		time.Sleep(100 * time.Millisecond)
	}

	convergenceTime := time.Since(start)

	output.WriteString(fmt.Sprintf("Convergence Time: %d ms\n", convergenceTime.Milliseconds()))
	output.WriteString(fmt.Sprintf("Stale Reads: %d\n", staleReads))
	output.WriteString(fmt.Sprintf("Key: %s\n", key))

	writeResult(resultFile("scenario4"), output.String())
	fmt.Println(output.String())
}

func main() {
	modeFlag := flag.String("mode", "eventual", "mode of currently running replicas: eventual or strong")
	flag.Parse()

	mode = *modeFlag

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("usage:")
		fmt.Println("  go run client/scenario_runner.go --mode eventual scenario1")
		fmt.Println("  go run client/scenario_runner.go --mode eventual scenario2")
		fmt.Println("  go run client/scenario_runner.go --mode eventual scenario3")
		fmt.Println("  go run client/scenario_runner.go --mode eventual scenario4")
		fmt.Println("  go run client/scenario_runner.go --mode strong scenario1")
		fmt.Println("  go run client/scenario_runner.go --mode strong scenario2")
		fmt.Println("  go run client/scenario_runner.go --mode strong scenario3")
		fmt.Println("  go run client/scenario_runner.go --mode strong scenario4")
		return
	}

	switch args[0] {
	case "scenario1":
		scenario1()
	case "scenario2":
		scenario2()
	case "scenario3":
		scenario3()
	case "scenario4":
		scenario4()
	default:
		fmt.Println("unknown scenario")
	}
}