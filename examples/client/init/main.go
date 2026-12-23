package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/newcoze/newcoze-go"
)

// This examples demonstrates how to initialize the Newcoze client with different configurations.
func main() {
	// Get the space api key.
	token := os.Getenv("NEWCOZE_API_TOKEN")
	authCli := newcoze.NewTokenAuth(token)

	// The SDK does not embed any endpoint: the base url is required.
	apiBase := os.Getenv("NEWCOZE_API_BASE")

	// 1. Initialize with the minimal configuration
	client1 := newcoze.NewAPI(authCli, apiBase)
	fmt.Println("client 1:", client1)

	// 2. Initialize with custom HTTP client
	customClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
		},
	}
	client2 := newcoze.NewAPI(authCli, apiBase,
		newcoze.WithHttpClient(customClient),
	)
	fmt.Println("client 2:", client2)
}
