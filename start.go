package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os/exec"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./students.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/", loginHandler)

	log.Println("Server started at :8080")
	http.ListenAndServe(":8080", nil)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.ServeFile(w, r, "login.html")
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	// Verify BOTH username and password
	var dbUsername string
	err := db.QueryRow("SELECT username FROM users WHERE username = ? AND password = ?", username, password).Scan(&dbUsername)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Spawn container if not already running
	containerName := username
	if !isContainerRunning(containerName) {
		cmd := exec.Command("go", "run", "spawner.go", username, password)
		cmd.Stdout = log.Writer()
		cmd.Stderr = log.Writer()
		if err := cmd.Run(); err != nil {
			http.Error(w, "Failed to spawn environment", http.StatusInternalServerError)
			return
		}
	}

	// Wait until container is running
	timeout := time.Now().Add(30 * time.Second)
	for {
		if isContainerRunning(containerName) {
			break
		}
		if time.Now().After(timeout) {
			http.Error(w, "Container did not start in time", http.StatusGatewayTimeout)
			return
		}
		time.Sleep(2 * time.Second)
	}

	// Render success page with link
	tmpl := `
		<html>
		<head><title>Welcome</title></head>
		<body>
			<p>Login successful!</p>
			<p><a href="http://{{.Username}}.pwd.asmryz.com" target="_blank">Go to your environment</a></p>
		</body>
		</html>`
	t, _ := template.New("page").Parse(tmpl)
	t.Execute(w, struct{ Username string }{Username: username})
}

// Helper to check if container is running
func isContainerRunning(containerName string) bool {
	cmd := exec.Command("docker", "ps", "-a", "--filter", "name="+containerName, "--format", "{{.ID}}::{{.Names}}::{{.Image}}::{{.Status}}::{{.Ports}}")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return len(out) > 0
}
