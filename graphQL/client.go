package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type GraphQLRequest struct {
	Query string `json:"query"`
}

type GraphQLResponse struct {
	Data   interface{} `json:"data"`
	Errors []string    `json:"errors"`
}

func sendGraphQLQuery(query string) {
	req := GraphQLRequest{Query: query}
	reqBody, _ := json.Marshal(req)

	resp, err := http.Post("http://localhost:8080/graphql", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		log.Fatal("Error sending request:", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Println("Query:", query)
	fmt.Println("Response:")

	var result map[string]interface{}
	json.Unmarshal(body, &result)
	prettyJSON, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(prettyJSON))
	fmt.Println("---")
}

func main() {
	fmt.Println("🧪 Testing GraphQL API...")

	// Test 1: Get all users
	sendGraphQLQuery(`{
		users {
			id
			name
			age
		}
	}`)

	// Test 2: Get specific user
	sendGraphQLQuery(`{
		user(id: "1") {
			name
			age
		}
	}`)

	// Test 3: Get user with only name
	sendGraphQLQuery(`{
		user(id: "2") {
			name
		}
	}`)
}
