package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func isContainerRunning(containerName string) string {
	cmd := exec.Command("docker", "ps", "-a",
		"--filter", "name="+containerName,
		"--format", "{{.ID}}::{{.Names}}::{{.Image}}::{{.Status}}::{{.Ports}}")

	out, err := cmd.Output()
	if err != nil {
		fmt.Println("Error running docker command:", err)
		return ""
	}

	// Trim spaces and newlines
	result := strings.TrimSpace(string(out))
	if result == "" {
		fmt.Println("No container found with name:", containerName)
		return ""
	}

	fmt.Println("Container status:", result)
	return result
}

func main() {
	isContainerRunning("asim")
}
