package bootstrap

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const k3dVersion = "v5.8.3"
const kubectlVersion = "v1.32.0"

func CheckTool(toolname string) error {
	_, err := exec.LookPath(toolname)
	if err == nil {
		return nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("Missing home directory: %v", err)
	}
	cachePath := filepath.Join(home, ".gauntlet", "bin")

	binName := toolname

	if runtime.GOOS == "windows" {
		binName = toolname + ".exe"
	}

	_, err = os.Stat(filepath.Join(cachePath, binName))
	if err != nil {
		fmt.Println("Would try to download " + toolname)
	}

	return nil
}

func toolURL(toolname string) (string, error) {
	switch toolname {
	case "k3d":
		binName := fmt.Sprintf("k3d-%s-%s", runtime.GOOS, runtime.GOARCH)
		if runtime.GOOS == "windows" {
			binName = binName + ".exe"
		}

		return fmt.Sprintf("https://github.com/k3d-io/k3d/releases/download/%s/%s", k3dVersion, binName), nil
	case "kubectl":
		binName := "kubectl"
		if runtime.GOOS == "windows" {
			binName = binName + ".exe"
		}

		return fmt.Sprintf("https://dl.k8s.io/release/%s/bin/%s/%s/%s", kubectlVersion, runtime.GOOS, runtime.GOARCH, binName), nil
	default:
		return "", fmt.Errorf("Unknown tool")
	}
}

func downloadFile(url, destPath string) error {
	err := os.MkdirAll(filepath.Dir(destPath), 0o755)
	if err != nil {
		return fmt.Errorf("Unable to create destination path: %v", err)
	}

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Unable to download from %s: %v", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Error whilst downloading: %v", resp.Status)
	}

	os.Create(destPath + ".tmp")
}
