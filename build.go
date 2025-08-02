//go:build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run build.go [all|linux|windows|macos|clean]")
		return
	}

	command := os.Args[1]

	switch command {
	case "all":
		buildAll()
	case "linux":
		buildLinux()
	case "windows":
		buildWindows()
	case "macos":
		buildMacOS()
	case "clean":
		clean()
	default:
		fmt.Printf("Unknown command: %s\n", command)
	}
}

func buildAll() {
	fmt.Println("Building for all platforms...")
	buildLinux()
	buildWindows()
	buildMacOS()
}

func buildLinux() {
	fmt.Println("Building for Linux...")
	build("linux", "amd64", "releases/linux/practical-skyline-queries")
}

func buildWindows() {
	fmt.Println("Building for Windows...")
	build("windows", "amd64", "releases/windows/practical-skyline-queries.exe")
}

func buildMacOS() {
	fmt.Println("Building for macOS...")
	build("darwin", "amd64", "releases/macos/practical-skyline-queries")
}

func build(goos, goarch, output string) {
	os.MkdirAll(filepath.Dir(output), 0755)

	cmd := exec.Command("go", "build", "-o", output)
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error building for %s/%s: %v\n", goos, goarch, err)
	} else {
		fmt.Printf("Successfully built: %s\n", output)
	}
}

func clean() {
	fmt.Println("Cleaning build artifacts...")
	os.RemoveAll("bin")
	os.RemoveAll("releases")
	fmt.Println("Clean complete!")
}
