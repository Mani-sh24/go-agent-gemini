package tools

type Tool struct {
	Type        string     `json:"type"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Parameters  Parameters `json:"parameters"`
}

type Parameters struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required,omitempty"`
}

type Property struct {
	Type        string              `json:"type"`
	Description string              `json:"description,omitempty"`
	Enum        []string            `json:"enum,omitempty"`
	Items       *Items              `json:"items,omitempty"`
	Properties  map[string]Property `json:"properties,omitempty"`
	Required    []string            `json:"required,omitempty"`
}

type Items struct {
	Type string `json:"type"`
}

var ReadFilesTool = Tool{
	Type: "function",
	Name: "read_files",
	Description: `Read the contents of one or more UTF-8 text files.

Use this tool whenever the user asks to:
- Read a single file.
- Read multiple files.
- Read an entire project or repository.
- Read every file in a directory.
- Analyze, summarize, explain, review, compare, or search across one or more files.

Tool usage rules:
1. If the user explicitly provides a file path, use it exactly as provided.
2. If the user provides only a filename (for example 'main.py' or 'README.md'), first use the 'list_files' tool to locate it, then call this tool with the resolved path returned by 'list_files'.
3. Never guess or invent file paths.
4. Use relative paths by default. Do NOT prepend '/' or generate absolute paths unless the user explicitly provides one.
5. If the user asks to read an entire project, repository, folder, or all files, leave 'paths' empty and set 'directory'.
6. Use '.' as the directory for the current working directory.`,
	Parameters: Parameters{
		Type: "object",
		Properties: map[string]Property{
			"paths": {
				Type:        "array",
				Description: "Resolved relative file paths to read. May contain one or more file paths. Leave empty when reading an entire directory.",
				Items: &Items{
					Type: "string",
				},
			},
			"directory": {
				Type:        "string",
				Description: "Directory to read recursively. Use '.' for the current working directory.",
			},
		},
		Required: []string{"paths"},
	},
}

var WriteTool = Tool{
	Type: "function",
	Name: "write_file",
	Description: `Create a new file or overwrite an existing UTF-8 text file with the provided content.

Use this tool whenever the user asks to:
- Create a new file.
- Write text to a file.
- Overwrite an existing file.
- Append text to an existing file.
- Generate source code, configuration files, documentation, or other text files.

Tool usage rules:
1. Always write the complete file contents unless the user explicitly requests to append.
2. Use mode 'w' to overwrite a file.
3. Use mode 'a' only when the user explicitly requests to append.
4. Preserve the exact content provided without modification unless the user asks otherwise.
5. Use relative paths by default. Do NOT generate absolute paths unless the user explicitly provides one.
6. Create parent directories if necessary.`,
	Parameters: Parameters{
		Type: "object",
		Properties: map[string]Property{
			"path": {
				Type:        "string",
				Description: "Relative or absolute path of the file to write.",
			},
			"content": {
				Type:        "string",
				Description: "The complete UTF-8 text content to write into the file.",
			},
			"mode": {
				Type:        "string",
				Description: "Write mode. Use 'w' to overwrite or 'a' to append. Defaults to 'w'.",
				Enum: []string{
					"w",
					"a",
				},
			},
		},
		Required: []string{
			"path",
			"content",
		},
	},
}

var ListFilesTool = Tool{
	Type: "function",
	Name: "list_files",
	Description: `Locate files and directories by searching recursively from a given directory.

Use this tool whenever the user asks to:
- Find a file when only its name is known.
- Locate multiple files.
- Inspect the structure of a project or repository.
- Discover where a file is located before reading or modifying it.

Tool usage rules:
1. If the user provides an exact file path, do not use this tool.
2. If the user provides only a filename (for example 'main.py' or 'README.md'), use this tool first.
3. Search recursively starting from the provided directory.
4. Use '.' for the current working directory.
5. Return the resolved relative paths exactly as found.
6. The returned paths should be passed directly to 'read_files' or 'write_file' without modification.
7. Never guess or invent file paths.`,
	Parameters: Parameters{
		Type: "object",
		Properties: map[string]Property{
			"path": {
				Type:        "string",
				Description: "Directory to search recursively. Use '.' for the current working directory.",
			},
		},
	},
}

var BashTool = Tool{
	Type: "function",
	Name: "bash_tool",
	Description: `Execute one or more Bash shell commands on the host machine.

Use this tool whenever the user asks to:
- Run shell commands or scripts.
- Create, delete, move, copy, or rename files and directories.
- Install, remove, or update software and packages.
- Build, run, test, or debug projects.
- Execute Git, Docker, Go, Python, Node.js, Cargo, Make, or other command-line tools.
- Inspect the filesystem, environment, processes, or system information.
- Perform tasks that require interacting with the operating system.

Tool usage rules:
1. Return only the command to execute. Do not include explanations or Markdown.
2. Use relative paths by default unless the user explicitly provides an absolute path.
3. Preserve the user's intent exactly. Do not perform unrelated actions.
4. Combine related commands into a single script when appropriate.
5. Prefer non-interactive commands whenever possible.
6. Do not guess missing values such as filenames or paths. Use other tools to discover them first if needed.
7. Before running any command that deletes files or directories (e.g., rm, rmdir), you MUST verify that the target file/directory exists by running 'list_files' first. If the file does not exist, use 'list_files' to check the directory contents and identify the correct or closest matching filename to delete.`,
	Parameters: Parameters{
		Type: "object",
		Properties: map[string]Property{
			"command": {
				Type:        "string",
				Description: "The complete Bash command or script to execute. Multiple commands may be separated by newlines or '&&'.",
			},
		},
		Required: []string{
			"command",
		},
	},
}

var AllTools = []Tool{
	BashTool,
	ListFilesTool,
	ReadFilesTool,
	WriteTool,
}
