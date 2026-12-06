package bootstrap

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const k3dVersion = "v5.8.3"
const kubectlVersion = "v1.32.0"

func CheckTool(toolname string) (string, error) {
	path, err := exec.LookPath(toolname)
	if err == nil {
		return path, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Missing home directory: %v", err)
	}
	cachePath := filepath.Join(home, ".gauntlet", "bin")

	binName := toolname

	if runtime.GOOS == "windows" {
		binName = toolname + ".exe"
	}

	destPath := filepath.Join(cachePath, binName)

	_, err = os.Stat(destPath)
	if err != nil {
		url, err := toolURL(toolname)
		if err != nil {
			return "", err
		}
		fmt.Println(fmt.Sprintf("Downloading %s...", toolname))
		err = downloadFile(url, destPath)
		if err != nil {
			return "", err
		}
	}

	return destPath, nil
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

	tmpPath := destPath + ".tmp"

	out, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("Unable to create temp directory: %v", err)
	}

	_, err = io.Copy(out, resp.Body)
	out.Close()
	if err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("Unable to copy files to temp directory, removing %s: %v", tmpPath, err)
	}

	os.Chmod(tmpPath, 0o755)
	os.Rename(tmpPath, destPath)

	return nil
}
