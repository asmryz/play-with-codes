package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os/exec"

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

	http.HandleFunc("/", loginPage)
	http.HandleFunc("/login", loginHandler)
	// Serve login.css as a static file
	http.Handle("/login.css", http.FileServer(http.Dir(".")))
	http.Handle("/global.css", http.FileServer(http.Dir(".")))

	log.Println("Login page running at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Helper to check if container is running
func isContainerRunning(containerName string) string {
	cmd := exec.Command("docker", "ps", "-a", "--filter", "name="+containerName, "--format", "{{.ID}}::{{.Names}}::{{.Image}}::{{.Status}}::{{.Ports}}")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	fmt.Printf("RAW OUTPUT: [%q]\n", string(out))
	return string(out)
}

func loginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.ServeFile(w, r, "login.html")
		return
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	userID := r.FormValue("userid")
	password := r.FormValue("password")

	var storedUsername, storedPassword string
	err := db.QueryRow("SELECT username, password FROM users WHERE username = ? AND password = ?", userID, password).Scan(&storedUsername, &storedPassword)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusUnauthorized)
		return
	}

	if password != storedPassword {
		http.Error(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	// Spawn container if not running
	//spawnContainer(userID, password)
	status := isContainerRunning(userID)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	url := fmt.Sprintf("http://%s.pwd.asmryz.com", userID)
	fmt.Fprintf(w, "<div>Login successful!</div><pre>%s</pre><a href='%s'>Go to your environment</a>", status, url)
}

func spawnContainer(userID, password string) {
	log.Printf("Spawning container for %s...", userID)

	cmd := exec.Command("docker", "run", "-d",
		"--name", userID,
		"--network=pwd-setup_pwdnet",
		"-e", "PASSWORD="+password,
		"-v", "./students/"+userID+"/projects:/home/coder/projects",
		"code-server-image",
		"--bind-addr", "0.0.0.0:8443", "/home/coder")

	cmd.Stdout = log.Writer()
	cmd.Stderr = log.Writer()
	cmd.Run()
}
