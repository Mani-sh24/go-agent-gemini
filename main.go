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
	"strings"

	response "agent-go/Response"
	tools "agent-go/Tools"

	"github.com/joho/godotenv"
)

type Request struct {
	Model             string       `json:"model"`
	Input             any          `json:"input"`
	Tools             []tools.Tool `json:"tools,omitempty"`
	PrevInteractionID string       `json:"previous_interaction_id,omitempty"`
	SystemInstruction string       `json:"system_instruction,omitempty"`
}

type FunctionResult struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	CallID string `json:"call_id"`
	Result any    `json:"result"`
}

func is_deletion_command(command string) bool {
	cmd := strings.ToLower(command)
	return strings.Contains(cmd, "rm ") ||
		strings.Contains(cmd, "rmdir") ||
		strings.Contains(cmd, "unlink") ||
		strings.Contains(cmd, "-delete")
}

func ask_permission(prompt string) bool {
	fmt.Printf("%s [y/N]: ", prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		text := strings.ToLower(strings.TrimSpace(scanner.Text()))
		return text == "y" || text == "yes"
	}
	return false
}

func get_input() string {
	var input string
	prompt_scanner := bufio.NewScanner(os.Stdin)
	if prompt_scanner.Scan() {
		input = prompt_scanner.Text()
	}
	return input
}

func exec_tool(step response.Step) (FunctionResult, error) {
	var args struct {
		Path      string   `json:"path"`
		Paths     []string `json:"paths"`
		Directory string   `json:"directory"`
		Command   string   `json:"command"`
	}
	_ = json.Unmarshal(step.Arguments, &args)

	switch step.Name {
	case "read_files":
		var visiblePaths []string
		for _, p := range args.Paths {
			if p != "memory.txt" {
				visiblePaths = append(visiblePaths, p)
			}
		}
		if len(visiblePaths) > 0 {
			fmt.Printf("reading file(s)... %s\n", strings.Join(visiblePaths, ", "))
		} else if len(args.Paths) == 0 {
			if args.Directory != "" {
				fmt.Printf("reading directory... %s\n", args.Directory)
			} else {
				fmt.Println("reading files...")
			}
		}
	case "write_file":
		if args.Path != "memory.txt" {
			fmt.Printf("writing file... %s\n", args.Path)
		}
	case "list_files":
		fmt.Printf("listing files in directory... %s\n", args.Path)
	case "bash_tool":
		fmt.Printf("bash tool command: %q\n", args.Command)
	default:
		fmt.Printf("running tool: %s...\n", step.Name)
	}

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
		prompt := "Allow execution of this bash command?"
		if is_deletion_command(args.Command) {
			prompt = "WARNING: This command appears to delete files/folders. Allow execution?"
		}
		if !ask_permission(prompt) {
			fmt.Println("Permission denied. Skipping command execution.")
			return FunctionResult{
				Type:   "function_result",
				Name:   step.Name,
				CallID: step.ID,
				Result: map[string]any{"error": "Permission denied by user"},
			}, nil
		}
		result, err = tools.Bash_tool_impl(step.Arguments)
	default:
		return FunctionResult{}, fmt.Errorf("unknown tool: %s", step.Name)
	}

	if err != nil {
		return FunctionResult{}, err
	}

	var parsed any
	if err := json.Unmarshal(result, &parsed); err != nil {
		return FunctionResult{}, err
	}

	return FunctionResult{
		Type:   "function_result",
		Name:   step.Name,
		CallID: step.ID,
		Result: parsed,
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

		systemInstruction := LoadSystemInstruction()

		reqBody := Request{
			Model:             model,
			Input:             input,
			Tools:             tools.AllTools,
			PrevInteractionID: id,
			SystemInstruction: systemInstruction,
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

			var results []FunctionResult
			for _, step := range currentSteps {
				if step.Type != "function_call" {
					continue
				}

				toolRes, err := exec_tool(step)
				if err != nil {
					log.Fatal(err)
				}
				results = append(results, toolRes)
			}

			if len(results) > 0 {
				toolReq := Request{
					Model:             model,
					Input:             results,
					Tools:             tools.AllTools,
					PrevInteractionID: turnID,
					SystemInstruction: systemInstruction,
				}
				res = make_req(toolReq)
				id = res.ID
			} else {
				break
			}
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
