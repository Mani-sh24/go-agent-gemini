# agent-go

`agent-go` is a Go-based chat application designed to interact with the Gemini API, enabling conversational AI with the capability to execute various tools. This project leverages the `godotenv` library for environment variable management and implements a robust interaction loop to handle multi-turn conversations and tool calls.

`This project readme and project summarisation was done by this agent.`

## Technologies Used

*   **Go**: The primary programming language.
*   **Gemini API**: For natural language processing and conversational AI.
*   **`github.com/joho/godotenv`**: For loading environment variables from a `.env` file.

## Features

*   **Interactive Chat**: Engage in conversations with the Gemini model.
*   **Tool Execution**: The application can execute predefined tools based on the model's responses, including:
    *   `list_files`: List files and directories.
    *   `read_files`: Read the content of files.
    *   `write_file`: Create or modify files.
    *   `bash_tool`: Execute arbitrary Bash commands.
*   **Environment Variable Management**: Securely load API keys and other configurations from a `.env` file.

## Setup and Installation

### Prerequisites

*   Go (version 1.26.4 or higher)
*   A Gemini API Key

### Steps

1.  **Clone the Repository**:
    ```bash
    git clone <repository-url>
    cd agent-go
    ```

2.  **Create a `.env` file**:
    Create a file named `.env` in the root directory of the project and add your Gemini API key:
    ```
    GEMINI_KEY = your_gemini_api_key_here
    ```

3.  **Install Dependencies**:
    The project uses Go modules. Install the required dependencies by running:
    ```bash
    go mod tidy
    ```

4.  **Build the Application**:
    ```bash
    go build -o agent-go
    ```

## Usage

To start the chat application, run the executable:

```bash
./agent-go
```

You can then type your prompts into the console. To exit the application, type `exit`.

### Example Interaction

```
> Hello, what can you do?
(Gemini response)
> List all files in the current directory.
(Tool execution and Gemini response with file list)
```