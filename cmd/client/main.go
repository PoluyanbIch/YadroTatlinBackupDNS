package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

var serverURL string

type DNSResponse struct {
	Servers []string `json:"servers"`
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "dns-cli",
		Short: "CLI client to manage remote DNS servers",
	}

	rootCmd.PersistentFlags().StringVarP(&serverURL, "server", "s", "http://localhost:8080", "Server API URL")

	var listCmd = &cobra.Command{
		Use:   "list",
		Short: "Get a list of all DNS servers",
		Run: func(cmd *cobra.Command, args []string) {
			resp, err := http.Get(serverURL + "/api/dns")
			if err != nil {
				fmt.Printf("Error connecting to server: %v\n", err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				fmt.Printf("Server returned error: %s\n", resp.Status)
				return
			}

			var result DNSResponse
			json.NewDecoder(resp.Body).Decode(&result)
			fmt.Println("Current DNS Servers:")
			for _, ip := range result.Servers {
				fmt.Printf(" - %s\n", ip)
			}
		},
	}

	var addCmd = &cobra.Command{
		Use:   "add [ip]",
		Short: "Add a new DNS server",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ip := args[0]
			payload, _ := json.Marshal(map[string]string{"ip": ip})

			resp, err := http.Post(serverURL+"/api/dns", "application/json", bytes.NewBuffer(payload))
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusCreated {
				fmt.Println("DNS server added successfully.")
			} else {
				body, _ := io.ReadAll(resp.Body)
				fmt.Printf("Error: %s\n", string(body))
			}
		},
	}

	var removeCmd = &cobra.Command{
		Use:   "remove [ip]",
		Short: "Remove a DNS server",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ip := args[0]
			payload, _ := json.Marshal(map[string]string{"ip": ip})
			req, _ := http.NewRequest(http.MethodDelete, serverURL+"/api/dns", bytes.NewBuffer(payload))
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				fmt.Println("DNS server removed successfully.")
			} else {
				body, _ := io.ReadAll(resp.Body)
				fmt.Printf("Error: %s\n", string(body))
			}
		},
	}

	rootCmd.AddCommand(listCmd, addCmd, removeCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
