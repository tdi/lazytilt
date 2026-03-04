package tilt

import "time"

// Resource represents a Tilt-managed resource.
type Resource struct {
	Name           string
	RuntimeStatus  RuntimeStatus
	UpdateStatus   UpdateStatus
	BuildHistory   []BuildRecord
	CurrentBuild   *BuildRecord
	Endpoints      []string
	PodName        string
	PodStatus      string
	PodRestarts    int
	DisableStatus  string
	LastDeployTime time.Time
	TriggerMode    int
	ResourceType   string
}

type RuntimeStatus string

const (
	RuntimeOK            RuntimeStatus = "ok"
	RuntimePending       RuntimeStatus = "pending"
	RuntimeError         RuntimeStatus = "error"
	RuntimeNotApplicable RuntimeStatus = "not_applicable"
	RuntimeDisabled      RuntimeStatus = "disabled"
)

type UpdateStatus string

const (
	UpdateOK            UpdateStatus = "ok"
	UpdatePending       UpdateStatus = "pending"
	UpdateError         UpdateStatus = "error"
	UpdateNone          UpdateStatus = "none"
	UpdateNotApplicable UpdateStatus = "not_applicable"
)

type BuildRecord struct {
	StartTime    time.Time
	FinishTime   time.Time
	Error        string
	IsCrashBuild bool
}

// Session holds Tilt session-level information.
type Session struct {
	TiltVersion string
	StartTime   time.Time
	FatalError  string
}

// LogEntry represents a single log line.
type LogEntry struct {
	Timestamp  time.Time
	ResourceID string
	Message    string
	Level      string
}
