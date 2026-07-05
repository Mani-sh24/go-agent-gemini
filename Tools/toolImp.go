package tools

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
)

type Arguments_tool_impl struct {
	Path      string   `json:"path,omitempty"`
	Paths     []string `json:"paths,omitempty"`
	Directory string   `json:"directory,omitempty"`
	Content   string   `json:"content,omitempty"`
	Mode      string   `json:"mode,omitempty"`
	Command   string   `json:"command,omitempty"`
}

func List_files_impl(arguments json.RawMessage) (json.RawMessage, error) {
	var args Arguments_tool_impl

	if err := json.Unmarshal(arguments, &args); err != nil {
		return nil, err
	}

	files, err := os.ReadDir(args.Path)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, file := range files {
		names = append(names, file.Name())
	}

	return json.Marshal(map[string][]string{
		"files": names,
	})
}

func Read_files_impl(arguments json.RawMessage) (json.RawMessage, error) {
	var args Arguments_tool_impl
	if err := json.Unmarshal(arguments, &args); err != nil {
		return nil, err
	}

	results := make(map[string]string)

	for _, path := range args.Paths {
		data, err := os.ReadFile(path)
		if err != nil {
			results[path] = "ERROR: " + err.Error()
			continue
		}
		results[path] = string(data)
	}

	return json.Marshal(map[string]any{
		"files": results,
	})
}

func Write_file_impl(arguments json.RawMessage) (json.RawMessage, error) {
	var args Arguments_tool_impl
	if err := json.Unmarshal(arguments, &args); err != nil {
		return nil, err
	}

	mode := args.Mode
	if mode == "" {
		mode = "w"
	}

	var flag int
	switch mode {
	case "a":
		flag = os.O_APPEND | os.O_CREATE | os.O_WRONLY
	default: // "w"
		flag = os.O_TRUNC | os.O_CREATE | os.O_WRONLY
	}

	f, err := os.OpenFile(args.Path, flag, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if _, err := f.WriteString(args.Content); err != nil {
		return nil, err
	}

	return json.Marshal(map[string]any{
		"path":    args.Path,
		"mode":    mode,
		"written": len(args.Content),
	})
}

func Bash_tool_impl(arguments json.RawMessage) (json.RawMessage, error) {
	var args Arguments_tool_impl
	if err := json.Unmarshal(arguments, &args); err != nil {
		return nil, err
	}

	cmd := exec.Command("bash", "-c", args.Command)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	exitCode := 0
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, runErr
		}
	}

	return json.Marshal(map[string]any{
		"stdout":    stdout.String(),
		"stderr":    stderr.String(),
		"exit_code": exitCode,
	})
}
