package models

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Application struct {
	ID             string            `json:"id"`
	UserID         string            `json:"user_id"`
	Name           string            `json:"name"`
	Description    string            `json:"description"`
	RepositoryURL  string            `json:"repository_url"`
	Branch         string            `json:"branch"`
	ComposePath    string            `json:"compose_path"`
	Port           int               `json:"port"`
	Status         string            `json:"status"`
	EnvVars        map[string]string `json:"env_vars"`
	LastDeployedAt *time.Time        `json:"last_deployed_at,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type Deployment struct {
	ID              string     `json:"id"`
	ApplicationID   string     `json:"application_id"`
	ApplicationName string     `json:"application_name,omitempty"`
	UserID          string     `json:"user_id,omitempty"`
	Branch          string     `json:"branch"`
	CommitHash      string     `json:"commit_hash"`
	Status          string     `json:"status"`
	Logs            string     `json:"logs"`
	StartedAt       time.Time  `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Container struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Image   string   `json:"image"`
	Status  string   `json:"status"`
	State   string   `json:"state"`
	Ports   []string `json:"ports"`
	Created string   `json:"created"`
	CPU     string   `json:"cpu"`
	Memory  string   `json:"memory"`
}

type DockerImage struct {
	ID         string `json:"id"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Size       string `json:"size"`
	Created    string `json:"created"`
}

type NetworkInfo struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Driver     string   `json:"driver"`
	Scope      string   `json:"scope"`
	Subnet     string   `json:"subnet"`
	Containers []string `json:"containers"`
}

type Backup struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id,omitempty"`
	AppName       string    `json:"app_name,omitempty"`
	Name          string    `json:"name"`
	BackupType    string    `json:"backup_type"`
	SizeBytes     int64     `json:"size_bytes"`
	Checksum      string    `json:"checksum"`
	Status        string    `json:"status"`
	FilePath      string    `json:"file_path"`
	CreatedAt     time.Time `json:"created_at"`
}

type Notification struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id,omitempty"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Level     string    `json:"level"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

type LogEntry struct {
	ID        string            `json:"id"`
	Source    string            `json:"source"`
	Level     string            `json:"level"`
	Message   string            `json:"message"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

type MetricPoint struct {
	Timestamp string  `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	Memory    float64 `json:"memory"`
	NetworkIn float64 `json:"network_in"`
}

type SystemMetrics struct {
	CPUPercent        float64       `json:"cpu_percent"`
	MemoryUsedGB      float64       `json:"memory_used_gb"`
	MemoryTotalGB     float64       `json:"memory_total_gb"`
	MemoryPercent     float64       `json:"memory_percent"`
	DiskUsedGB        float64       `json:"disk_used_gb"`
	DiskTotalGB       float64       `json:"disk_total_gb"`
	DiskPercent       float64       `json:"disk_percent"`
	NetworkRxMbps     float64       `json:"network_rx_mbps"`
	NetworkTxMbps     float64       `json:"network_tx_mbps"`
	Uptime            string        `json:"uptime"`
	GoRoutines        int           `json:"goroutines"`
	DockerAvailable   bool          `json:"docker_available"`
	ActiveContainers  int           `json:"active_containers"`
	TotalContainers   int           `json:"total_containers"`
	TotalApplications int           `json:"total_applications"`
	History           []MetricPoint `json:"history"`
}

type DashboardData struct {
	Metrics           SystemMetrics  `json:"metrics"`
	RecentDeployments []Deployment   `json:"recent_deployments"`
	RecentLogs        []LogEntry     `json:"recent_logs"`
	UnreadAlerts      int            `json:"unread_alerts"`
}
