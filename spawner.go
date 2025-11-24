package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func copyDir(src string, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Destination path
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		destPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			// Create directory if it doesn't exist
			return os.MkdirAll(destPath, info.Mode())
		}

		// Copy file
		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		destFile, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
		if err != nil {
			return err
		}
		defer destFile.Close()

		_, err = io.Copy(destFile, srcFile)
		return err
	})
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: spawner <student-name>")
		return
	}

	student := os.Args[1]
	password := os.Args[2] // simple password

	// Target student .vscode path
	targetPath := filepath.Join("students", student, "projects", "SEM-1", "C")

	// Create folder structure
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		err := os.MkdirAll(targetPath, 0755)
		if err != nil {
			fmt.Println("❌ Error creating project folders:", err)
			return
		}
		fmt.Println("📂 Created:", targetPath)

		// Copy default configs from ./C into student's .vscode
		err = copyDir("./C", targetPath)
		if err != nil {
			fmt.Println("❌ Error copying default configs:", err)
			return
		}
		fmt.Println("✅ Copied default .vscode configs into", targetPath)
	}

	cmd := exec.Command("docker", "run", "-d",
		"--name", student,
		"--network=pwd-setup_pwdnet",
		"-e", "PASSWORD="+password,
		"-v", "./students/"+student+"/projects:/home/coder/projects",
		"code-server-image",
		"--bind-addr", "0.0.0.0:8443", "/home/coder")
	// Dockerfile.code-server se build image

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("Error creating container:", err)
		return
	}

	fmt.Printf("Student: %s\nURL: http://%s.pwd.asmryz.com\nPassword: %s\n",
		student, student, password)
}
