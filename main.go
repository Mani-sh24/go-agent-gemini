package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	response "agent-go/Response"
	tools "agent-go/Tools"

	"github.com/joho/godotenv"
)

type Request struct {
	Model             string       `json:"model"`
	Input             string       `json:"input"`
	Tools             []tools.Tool `json:"tools,omitempty"`
	PrevInteractionID string       `json:"previous_interaction_id,omitempty"`
}

func get_input() string {
	var input string
	prompt_scanner := bufio.NewScanner(os.Stdin)
	if prompt_scanner.Scan() {
		input = prompt_scanner.Text()
	}
	return input
}

func exec_tool(step response.Step) (map[string]any, error) {
	var result json.RawMessage
	var err error

	switch step.Name {
	case "list_files":
		result, err = tools.List_files_impl(step.Arguments)
	case "read_files":
		result, err = tools.Read_files_impl(step.Arguments)
	case "write_file":
		result, err = tools.Write_file_impl(step.Arguments)
	case "bash_tool":
		result, err = tools.Bash_tool_impl(step.Arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", step.Name)
	}

	if err != nil {
		return nil, err
	}

	var parsed any
	if err := json.Unmarshal(result, &parsed); err != nil {
		return nil, err
	}

	return map[string]any{
		"type":   "tool_result",
		"name":   step.Name,
		"id":     step.ID,
		"result": parsed,
	}, nil
}
func make_req(reqBody Request) response.Response {
	geminiKey := os.Getenv("GEMINI_KEY")
	geminiURI := "https://generativelanguage.googleapis.com/v1beta/interactions"

	data, err := json.Marshal(reqBody)
	if err != nil {
		log.Fatal(err)
	}

	req, err := http.NewRequest("POST", geminiURI, bytes.NewBuffer(data))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", geminiKey)

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}

	if res.StatusCode != 200 {
		fmt.Printf("HTTP %d\n", res.StatusCode)
		fmt.Println(string(body))
		os.Exit(1)
	}

	var respp response.Response
	if err := json.Unmarshal(body, &respp); err != nil {
		log.Fatalf("Error unmarshaling: %v", err)
	}
	return respp
}

func chat() {
	model := "gemini-2.5-flash"
	var id string

	for {
		fmt.Print("> ")
		input := get_input()
		if input == "exit" {
			fmt.Println("Goodbye!")
			return
		}

		reqBody := Request{
			Model:             model,
			Input:             input,
			Tools:             tools.AllTools,
			PrevInteractionID: id,
		}

		res := make_req(reqBody)
		id = res.ID

		// Keep executing tools and re-calling the API as long as it
		// keeps requesting actions. Each follow-up request threads
		// through PrevInteractionID rather than resending history.
		for res.HasToolCalls() {
			// Snapshot steps BEFORE any reassignment, and only ever use res.ID
			// captured at the top of this turn, not one mutated mid-batch.
			currentSteps := res.Steps
			turnID := res.ID

			var lastRes response.Response
			for _, step := range currentSteps {
				if step.Type != "function_call" {
					continue
				}

				toolResMap, err := exec_tool(step)
				if err != nil {
					log.Fatal(err)
				}

				toolResData, err := json.Marshal(toolResMap)
				if err != nil {
					log.Fatal(err)
				}

				toolReq := Request{
					Model:             model,
					Input:             string(toolResData),
					Tools:             tools.AllTools,
					PrevInteractionID: turnID, // always the turn that produced this call
				}

				lastRes = make_req(toolReq)
			}

			res = lastRes
			id = res.ID
		}

		// No more tool calls — print the final text content.
		for _, step := range res.Steps {
			for _, c := range step.Content {
				fmt.Println(c.Text)
			}
		}
	}
}

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
	chat()
}
