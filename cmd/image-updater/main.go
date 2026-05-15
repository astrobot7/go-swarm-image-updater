package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/moby/moby/client"
)

type service struct {
	Name         string
	ID           string
	Image        string
	SHA          string
	OS           string
	Architecture string
}

type services struct {
	mu    sync.Mutex
	Items map[string]*service
}

const dockerHost = "tcp://192.168.1.178:2375"

func (s *services) String() string {
	var out string
	for k, v := range s.Items {
		out = fmt.Sprintf(`%s
Service: %s   Image: %s    %sSHA`, out, k, v.Image, v.SHA)
	}
	return out
}

func newServices() *services {
	return &services{
		Items: make(map[string]*service),
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)

	svcTicker := time.NewTicker(30 * time.Second)
	updaterTicker := time.NewTicker(10 * time.Second)

	apiClient, err := client.New(client.WithHost(dockerHost))
	if err != nil {
		slog.Error("Failed to create docker client", "error", err.Error())
		os.Exit(1)
	}
	defer apiClient.Close()

	info, err := apiClient.Info(ctx, client.InfoOptions{})
	if err != nil {
		slog.Error("Failed to fetch info", "error", err.Error())
	}
	slog.Info("Connected to docker server", "address", info.Info.Swarm.NodeAddr)

	slog.Info("Starting updater service")
	svcs := newServices()
	for {
		select {
		case <-c:
			slog.Info("Interrupt signal received shutting down server")
			os.Exit(1)
		case <-ctx.Done():
			slog.Info("Shutting down server")
		case <-svcTicker.C:
			svcCtx, _ := context.WithTimeout(ctx, 10*time.Second)
			err = svcs.fetchServices(svcCtx, apiClient)
			if err != nil {
				slog.Error("Failed to fetch service list", "error", err.Error())
			}
			slog.Info("Updated service list", "services", svcs.String())
		case <-updaterTicker.C:
			updaterCtx, _ := context.WithTimeout(ctx, 3*time.Minute)
			if err := svcs.run(updaterCtx, apiClient, dockerClient, dockerHost); err != nil {
				slog.Error("Failed to update images", "error", err.Error())
			}
		}
	}

}

func (s *services) run(ctx context.Context, c *net.Listener, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs error
	for name, s := range s.Items {
		latest, err := fetchLastestImageSHA(ctx, c, url, s.OS, s.Architecture, s.Image)
		if err != nil {
			errors.Join(errs, fmt.Errorf("failed to fetch new image digest for svc %s", name), err)
		}
		latest = stripSHA(latest)
		if latest != "" && latest != s.SHA {
			slog.Info("New version found", "old-sha", s.SHA, "new-sha", latest)
			if err := updateService(ctx, c, s.ID, name); err != nil {
				errors.Join(errs, fmt.Errorf("failed to update service for svc %s", name), err)
			}
		}
	}
	return errs
}

func fetchLastestImageSHA(ctx context.Context, c *net.Listener, host, os, arch, image string) (string, error) {

	if err != nil {
		return "", err
	}
	return "", nil
}

func stripSHA(s string) string {
	parts := strings.Split(s, ":")
	return parts[len(parts)-1]
}

func (s *services) fetchServices(ctx context.Context, c *client.Client) error {
	slog.Info("Fetching services")
	s.mu.Lock()
	defer s.mu.Unlock()
	svcs, err := c.ServiceList(ctx, client.ServiceListOptions{})
	if err != nil {
		return err
	}
	for _, svc := range svcs.Items {
		id := svc.ID
		info, err := c.ServiceInspect(ctx, id, client.ServiceInspectOptions{})
		if err != nil {
			return err
		}
		name := info.Service.Spec.Name
		s.Items[name] = &service{
			ID:    id,
			Name:  name,
			Image: info.Service.Spec.Labels["com.docker.stack.image"],
			SHA:   info.Service.Spec.TaskTemplate.ContainerSpec.Image,
		}

	}
	return nil
}

func updateService(ctx context.Context, c *client.Client, id, name string) error {
	slog.Info("Updating service", "service", name)
	_, err := c.ServiceUpdate(ctx, id, client.ServiceUpdateOptions{})
	return err
}
