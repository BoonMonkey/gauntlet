package cluster

import (
	"context"
	_ "embed"
	"os"
	"os/exec"
	"time"

	"github.com/BoonMonkey/gauntlet/internal/bootstrap"
)

//go:embed manifests/k3d-config.yaml
var k3dconfig []byte

func InitCluster() error {
	k3d, err := bootstrap.CheckTool("k3d")
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp("", "gauntlet-k3d-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	_, err = tmp.Write(k3dconfig)
	if err != nil {
		return err
	}

	err = tmp.Close()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, k3d, "cluster", "create", "--config", tmp.Name())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func DestoryCluster(purge bool) error {
	k3d, err := bootstrap.CheckTool("k3d")
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, k3d, "cluster", "delete", "gauntlet")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return nil
}
