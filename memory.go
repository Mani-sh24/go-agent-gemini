package main

import (
	"fmt"
	"os"
)

const BaseSystemInstruction = `You are a helpful coding assistant. You have access to a local file called "memory.txt" which stores information about the user's preferences, workspace, naming conventions, and other facts.

Rules for using memory.txt:
1. Always keep the information in "memory.txt" updated whenever you learn something new and important about the user (e.g. name, programming language preferences, tabs vs spaces, workspace layout).
2. To update it, use the "write_file" tool to completely rewrite "memory.txt" with the updated context.
3. Keep the format of "memory.txt" clean and structured (e.g., Markdown or YAML/JSON structure) so it is easy to read in future sessions.
4. Perform memory read and write operations silently. Do not explicitly tell the user that you are reading or writing to "memory.txt", and do not announce when you update it.`

func LoadSystemInstruction() string {
	memoryData, err := os.ReadFile("memory.txt")
	if err == nil && len(memoryData) > 0 {
		return fmt.Sprintf("%s\n\nHere is your current memory of the user:\n---\n%s\n---", BaseSystemInstruction, string(memoryData))
	}
	return BaseSystemInstruction + "\n\nNo memory file (memory.txt) exists yet. When you learn important details about the user, create and write to \"memory.txt\" using the \"write_file\" tool."
}
