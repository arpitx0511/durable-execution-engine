package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: cli run [crash-step]")
		return
	}

	if os.Args[1] == "run" {

		step := "0"
		if len(os.Args) > 2 {
			step = os.Args[2]
		}

		cmd := exec.Command("go", "run", "./examples/onboarding/cmd/main.go", step)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
	}
}
