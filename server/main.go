package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"server/api"
	"server/logging"
	"time"
)

type RetryConfig struct {
	MaxAttempts int
	Delay       time.Duration
}

// WithRetry wraps an HTTP request function with retry logic
func WithRetry(config RetryConfig, fn func() (*http.Response, error)) (*http.Response, error) {
	var resp *http.Response
	var err error

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		resp, err = fn()
		if err == nil {
			return resp, nil
		}

		if attempt < config.MaxAttempts {
			time.Sleep(config.Delay)
		}
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", config.MaxAttempts, err)
}

func main() {
	logging.Setuplog("server")

	retryConfig := RetryConfig{
		MaxAttempts: 10,
		Delay:       50 * time.Millisecond,
	}

	serverConfig := api.ServrConfig{
		Port:    8080,
		Address: "localhost",
	}
	apiServer := &api.ApiServer{}
	go apiServer.StartServing(serverConfig)

	// test the upload endpoint with dummy data for the upload API
	data := api.UploadRequest{
		Filename:     "test.txt",
		Size:         1024,
		ContentType:  "text/plain",
		Continuation: "",
	}
	jsonData, err := json.Marshal(data)
	resp, err := WithRetry(retryConfig, func() (*http.Response, error) {
		req, _ := http.NewRequestWithContext(context.TODO(), "POST", "http://localhost:8080/upload", bytes.NewReader(jsonData))
		return new(http.Client).Do(req)
	})
	if err != nil {
		log.Fatalf("error making request: %s", err)
	}

	defer resp.Body.Close()
	resp.Write(os.Stdout)
}
