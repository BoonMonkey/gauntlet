package bootstrap

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func RunDoctor() error {
	out, err := exec.Command("docker", "info").CombinedOutput()
	if err != nil {
		errMsg := string(out)

		if errors.Is(err, exec.ErrNotFound) {
			if runtime.GOOS == "windows" {
				return fmt.Errorf("Docker is not installed - Please install before continuing")
			}
		}

		if strings.Contains(errMsg, "error during connect") {
			if runtime.GOOS == "windows" {
				return fmt.Errorf("Docker daemon not running - Please start Docker Desktop")
			}
		}

		return fmt.Errorf("Error on docker info run: %v", strings.TrimSpace(errMsg))
	}

	fmt.Println("docker: OK!")

	_, err = CheckTool("k3d")
	if err != nil {
		return err
	}
	fmt.Println("k3d: OK!")

	_, err = CheckTool("kubectl")
	if err != nil {
		return err
	}
	fmt.Println("kubectl: OK!")
	return nil
}
