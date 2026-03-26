package engine

import (
	"context"
	"fmt"
	"log"

	"github.com/containerd/containerd"
	"github.com/containerd/containerd/cio"
	"github.com/containerd/containerd/namespaces"
	"github.com/containerd/containerd/oci"
)

type Engine struct {
	client *containerd.Client
	ctx    context.Context
}

func NewEngine(sock string) (*Engine, error) {
	client, err := containerd.New(sock)
	if err != nil {
		return nil, err
	}
	// 为你的编排工具创建一个专属的 namespace，避免与 docker/k8s 冲突
	ctx := namespaces.WithNamespace(context.Background(), "minicomposeneo")
	return &Engine{client: client, ctx: ctx}, nil
}

func (e *Engine) RunService(name, imageName string) error {
	log.Printf("Pulling image %s for service %s...\n", imageName, name)
	image, err := e.client.Pull(e.ctx, imageName, containerd.WithPullUnpack)
	if err != nil {
		return fmt.Errorf("pull error: %w", err)
	}

	log.Printf("Creating container %s...\n", name)
	container, err := e.client.NewContainer(
		e.ctx,
		name,
		containerd.WithImage(image),
		containerd.WithNewSnapshot(name+"-snapshot", image),
		containerd.WithNewSpec(oci.WithImageConfig(image)),
	)
	if err != nil {
		return fmt.Errorf("container create error: %w", err)
	}

	log.Printf("Creating task for %s...\n", name)
	task, err := container.NewTask(e.ctx, cio.NewCreator(cio.WithStdio))
	if err != nil {
		return fmt.Errorf("task create error: %w", err)
	}

	log.Printf("Starting %s...\n", name)
	if err := task.Start(e.ctx); err != nil {
		return err
	}
	return nil
}
