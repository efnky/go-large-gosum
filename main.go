package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
)

// High dependency count (AWS SDK v2 splits into many modules) → large go.sum, slow build.
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	// LoadDefaultConfig pulls the AWS SDK graph; no network/creds needed to run.
	_, _ = config.LoadDefaultConfig(context.Background())
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "go-large-gosum up on :%s\n", port)
	})
	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
