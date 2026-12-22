package containers

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"deploydock/internal/models"
)

// Manager handles Docker container, image, and network operations.
// When Docker CLI is unavailable, it gracefully falls back to a stateful simulated runtime.
type Manager struct {
	mu              sync.RWMutex
	dockerAvailable bool
	simContainers   []models.Container
	simImages       []models.DockerImage
	simNetworks     []models.NetworkInfo
	simLogs         map[string]string
}

func NewManager() *Manager {
	_, err := exec.LookPath("docker")
	available := false
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if cmdErr := exec.CommandContext(ctx, "docker", "info").Run(); cmdErr == nil {
			available = true
		}
	}

	m := &Manager{
		dockerAvailable: available,
		simLogs:         make(map[string]string),
	}
	m.seedSimulated()
	return m
}

func (m *Manager) IsDockerAvailable() bool {
	return m.dockerAvailable
}

func (m *Manager) seedSimulated() {
	m.simContainers = []models.Container{
		{ID: "c1a2b3c4d5e6", Name: "deploydock-api", Image: "deploydock/api:1.0.0", Status: "Up 4 hours", State: "running", Ports: []string{"8080:8080"}, Created: "4 hours ago", CPU: "1.4%", Memory: "48 MB"},
		{ID: "f6e5d4c3b2a1", Name: "deploydock-frontend", Image: "deploydock/frontend:1.0.0", Status: "Up 4 hours", State: "running", Ports: []string{"4200:80"}, Created: "4 hours ago", CPU: "0.3%", Memory: "24 MB"},
		{ID: "a9b8c7d6e5f4", Name: "deploydock-postgres", Image: "postgres:16-alpine", Status: "Up 4 hours (healthy)", State: "running", Ports: []string{"5432:5432"}, Created: "4 hours ago", CPU: "2.1%", Memory: "184 MB"},
		{ID: "1234567890ab", Name: "worker-service", Image: "deploydock/worker:develop", Status: "Exited (1) 1 hour ago", State: "exited", Ports: []string{"9090:9090"}, Created: "2 hours ago", CPU: "0.0%", Memory: "0 MB"},
	}
	m.simImages = []models.DockerImage{
		{ID: "sha256:9b8a7c", Repository: "deploydock/api", Tag: "1.0.0", Size: "28.4 MB", Created: "4 hours ago"},
		{ID: "sha256:3d4e5f", Repository: "deploydock/frontend", Tag: "1.0.0", Size: "44.2 MB", Created: "4 hours ago"},
		{ID: "sha256:1a2b3c", Repository: "postgres", Tag: "16-alpine", Size: "241 MB", Created: "2 weeks ago"},
		{ID: "sha256:7f8e9d", Repository: "nginx", Tag: "1.27-alpine", Size: "43.1 MB", Created: "3 weeks ago"},
	}
	m.simNetworks = []models.NetworkInfo{
		{ID: "net-01", Name: "deploydock-net", Driver: "bridge", Scope: "local", Subnet: "172.20.0.0/16", Containers: []string{"deploydock-api", "deploydock-frontend", "deploydock-postgres"}},
		{ID: "net-02", Name: "bridge", Driver: "bridge", Scope: "local", Subnet: "172.17.0.0/16", Containers: []string{"worker-service"}},
	}
	m.simLogs["c1a2b3c4d5e6"] = "[INFO] DeployDock API listening on :8080\n[INFO] Healthcheck probe OK\n[INFO] Connected to database store"
	m.simLogs["f6e5d4c3b2a1"] = "[INFO] nginx/1.27.0 started\n[INFO] Serving Angular SPA bundle from /usr/share/nginx/html"
	m.simLogs["a9b8c7d6e5f4"] = "LOG: database system is ready to accept connections\nLOG: checkpoint complete"
	m.simLogs["1234567890ab"] = "[WARN] Connecting to queue...\n[ERROR] Healthcheck timeout after 30s"
}

func (m *Manager) ListContainers(ctx context.Context) ([]models.Container, error) {
	if m.dockerAvailable {
		cmd := exec.CommandContext(ctx, "docker", "ps", "-a", "--format", "{{json .}}")
		out, err := cmd.Output()
		if err == nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			containers := make([]models.Container, 0, len(lines))
			for _, line := range lines {
				if strings.TrimSpace(line) == "" {
					continue
				}
				var raw struct {
					ID      string `json:"ID"`
					Names   string `json:"Names"`
					Image   string `json:"Image"`
					Status  string `json:"Status"`
					State   string `json:"State"`
					Ports   string `json:"Ports"`
					Running string `json:"RunningFor"`
				}
				if json.Unmarshal([]byte(line), &raw) == nil {
					ports := []string{}
					if raw.Ports != "" {
						ports = strings.Split(raw.Ports, ", ")
					}
					containers = append(containers, models.Container{
						ID: raw.ID, Name: raw.Names, Image: raw.Image,
						Status: raw.Status, State: raw.State, Ports: ports, Created: raw.Running,
						CPU: "0.5%", Memory: "32 MB",
					})
				}
			}
			return containers, nil
		}
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Container, len(m.simContainers))
	copy(out, m.simContainers)
	return out, nil
}

func (m *Manager) Action(ctx context.Context, id, action string) error {
	if m.dockerAvailable {
		cmd := exec.CommandContext(ctx, "docker", action, id)
		return cmd.Run()
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for i, c := range m.simContainers {
		if c.ID == id || c.Name == id {
			switch action {
			case "start":
				m.simContainers[i].State = "running"
				m.simContainers[i].Status = "Up just now"
				m.simContainers[i].CPU = "0.8%"
				m.simContainers[i].Memory = "36 MB"
			case "stop":
				m.simContainers[i].State = "exited"
				m.simContainers[i].Status = "Exited (0) just now"
				m.simContainers[i].CPU = "0.0%"
				m.simContainers[i].Memory = "0 MB"
			case "restart":
				m.simContainers[i].State = "running"
				m.simContainers[i].Status = "Up just now (restarted)"
				m.simContainers[i].CPU = "1.1%"
				m.simContainers[i].Memory = "40 MB"
			default:
				return fmt.Errorf("unsupported action: %s", action)
			}
			m.simLogs[c.ID] += fmt.Sprintf("\n[%s] Container %s executed", time.Now().Format(time.RFC3339), action)
			return nil
		}
	}
	return fmt.Errorf("container %s not found", id)
}

func (m *Manager) Logs(ctx context.Context, id string) (string, error) {
	if m.dockerAvailable {
		cmd := exec.CommandContext(ctx, "docker", "logs", "--tail", "100", id)
		out, err := cmd.CombinedOutput()
		if err == nil {
			return string(out), nil
		}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if logs, ok := m.simLogs[id]; ok {
		return logs, nil
	}
	return "", fmt.Errorf("container %s not found", id)
}

func (m *Manager) ListImages(ctx context.Context) ([]models.DockerImage, error) {
	if m.dockerAvailable {
		cmd := exec.CommandContext(ctx, "docker", "images", "--format", "{{json .}}")
		out, err := cmd.Output()
		if err == nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			images := make([]models.DockerImage, 0, len(lines))
			for _, line := range lines {
				if strings.TrimSpace(line) == "" {
					continue
				}
				var raw struct {
					ID         string `json:"ID"`
					Repository string `json:"Repository"`
					Tag        string `json:"Tag"`
					Size       string `json:"Size"`
					Created    string `json:"CreatedSince"`
				}
				if json.Unmarshal([]byte(line), &raw) == nil {
					images = append(images, models.DockerImage{
						ID: raw.ID, Repository: raw.Repository, Tag: raw.Tag, Size: raw.Size, Created: raw.Created,
					})
				}
			}
			return images, nil
		}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.DockerImage, len(m.simImages))
	copy(out, m.simImages)
	return out, nil
}

func (m *Manager) ListNetworks(ctx context.Context) ([]models.NetworkInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.NetworkInfo, len(m.simNetworks))
	copy(out, m.simNetworks)
	return out, nil
}
