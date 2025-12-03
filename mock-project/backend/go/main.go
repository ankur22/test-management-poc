package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type HelloRequest struct {
	Value string `json:"value"`
}

func main() {
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/hello", handleHello)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	addr := ":" + port
	fmt.Printf("Mock server starting on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	io.WriteString(w, htmlPage)
}

func handleHello(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req HelloRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(req)
}

const htmlPage = `<!DOCTYPE html>
<html>
<head>
	<title>Hello World</title>
</head>
<body>
	<h1 id="greeting">Hello World</h1>
	<input type="text" id="textbox" placeholder="Enter a value">
	<button id="submit" disabled>Submit</button>
	<script>
		const textbox = document.getElementById('textbox');
		const submit = document.getElementById('submit');
		const greeting = document.getElementById('greeting');

		textbox.addEventListener('input', function() {
			submit.disabled = textbox.value.trim() === '';
		});

		submit.addEventListener('click', async function() {
			const value = textbox.value.trim();
			if (!value) return;

			try {
				const response = await fetch('/api/hello', {
					method: 'POST',
					headers: {'Content-Type': 'application/json'},
					body: JSON.stringify({value: value})
				});

				if (!response.ok) {
					throw new Error('Request failed');
				}

				const data = await response.json();
				greeting.textContent = 'Hello ' + data.value;
			} catch (error) {
				greeting.textContent = 'Error: ' + error.message;
			}
		});
	</script>
</body>
</html>`
