package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const apiBase = "https://app.pakasir.com/api"

type Input struct {
	Params []struct {
		InputName string `json:"inputname"`
		CompValue string `json:"compvalue"`
	} `json:"params"`
}

type Output struct {
	Result interface{} `json:"result"`
	Error  string      `json:"error"`
}

func main() {
	var input Input
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		json.NewEncoder(os.Stdout).Encode(Output{Error: fmt.Sprintf("failed to decode input: %v", err)})
		return
	}

	// Extract parameters
	var (
		action          string
		project         string
		apiKey          string
		paymentMethod   string
		orderID         string
		amount          string
		transactionData string
	)

	for _, p := range input.Params {
		switch p.InputName {
		case "action":
			action = strings.TrimSpace(strings.ToLower(p.CompValue))
		case "project":
			project = strings.TrimSpace(p.CompValue)
		case "api_key":
			apiKey = strings.TrimSpace(p.CompValue)
		case "payment_method":
			paymentMethod = strings.TrimSpace(strings.ToLower(p.CompValue))
		case "order_id":
			orderID = strings.TrimSpace(p.CompValue)
		case "amount":
			amount = strings.TrimSpace(p.CompValue)
		case "transaction_data":
			transactionData = strings.TrimSpace(p.CompValue)
		}
	}

	// Validate required fields
	if project == "" {
		json.NewEncoder(os.Stdout).Encode(Output{Error: "project slug is required"})
		return
	}
	if apiKey == "" {
		json.NewEncoder(os.Stdout).Encode(Output{Error: "api_key is required"})
		return
	}

	// Parse amount to integer
	amountInt, _ := strconv.Atoi(amount)

	// Build base request body
	baseBody := map[string]interface{}{
		"project":  project,
		"order_id": orderID,
		"amount":   amountInt,
		"api_key":  apiKey,
	}

	// Merge extra transaction data if provided
	if transactionData != "" {
		var extra map[string]interface{}
		if err := json.Unmarshal([]byte(transactionData), &extra); err == nil {
			for k, v := range extra {
				baseBody[k] = v
			}
		}
	}

	var (
		result interface{}
		err    error
	)

	switch action {
	case "transaction_create":
		if paymentMethod == "" {
			json.NewEncoder(os.Stdout).Encode(Output{Error: "payment_method is required for transaction_create"})
			return
		}
		url := fmt.Sprintf("%s/transactioncreate/%s", apiBase, paymentMethod)
		result, err = doPost(url, baseBody)

	case "payment_simulation":
		url := fmt.Sprintf("%s/paymentsimulation", apiBase)
		result, err = doPost(url, baseBody)

	case "transaction_cancel":
		url := fmt.Sprintf("%s/transactioncancel", apiBase)
		result, err = doPost(url, baseBody)

	case "transaction_detail":
		url := fmt.Sprintf("%s/transactiondetail?project=%s&amount=%s&order_id=%s&api_key=%s",
			apiBase, project, amount, orderID, apiKey)
		result, err = doGet(url)

	default:
		result = map[string]string{"status": "action_not_implemented_yet", "action": action}
	}

	if err != nil {
		json.NewEncoder(os.Stdout).Encode(Output{Error: err.Error()})
		return
	}
	json.NewEncoder(os.Stdout).Encode(Output{Result: result})
}

func doPost(url string, body interface{}) (interface{}, error) {
	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return string(respBody), nil
	}

	return result, nil
}

func doGet(url string) (interface{}, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return string(respBody), nil
	}

	return result, nil
}
