package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	"acovia.net/amcl/internal/core"
)

const maxLogLines = 2000

type Event struct {
	Type string           `json:"type"`
	Job  *JobSnapshot     `json:"job,omitempty"`
	Line string           `json:"line,omitempty"`
	Code *core.DeviceCode `json:"device_code,omitempty"`
}

type Hub struct {
	mu   sync.Mutex
	subs map[chan []byte]struct{}
}

func NewHub() *Hub {
	return &Hub{subs: make(map[chan []byte]struct{})}
}

func (h *Hub) Subscribe() (<-chan []byte, func()) {
	channel := make(chan []byte, 64)
	h.mu.Lock()
	h.subs[channel] = struct{}{}
	h.mu.Unlock()
	cancel := func() {
		h.mu.Lock()
		if _, ok := h.subs[channel]; ok {
			delete(h.subs, channel)
			close(channel)
		}
		h.mu.Unlock()
	}
	return channel, cancel
}

func (h *Hub) Publish(event Event) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for channel := range h.subs {
		select {
		case channel <- data:
		default:
			// A slow browser must not block installs or the game process.
		}
	}
}

type Job struct {
	mu sync.RWMutex

	ID           string
	Kind         string
	Target       string
	InstanceName string
	Status       string
	Stage        string
	Message      string
	Error        string
	Progress     core.Progress
	StartedAt    time.Time
	FinishedAt   *time.Time
	DeviceCode   *core.DeviceCode
	Result       any

	logs              []string
	lastLoggedStage   string
	lastLoggedMessage string
	cancel            context.CancelFunc
	hub               *Hub
}

type JobSnapshot struct {
	ID           string           `json:"id"`
	Kind         string           `json:"kind"`
	Target       string           `json:"target"`
	InstanceName string           `json:"instance_name,omitempty"`
	Status       string           `json:"status"`
	Stage        string           `json:"stage,omitempty"`
	Message      string           `json:"message,omitempty"`
	Error        string           `json:"error,omitempty"`
	Progress     core.Progress    `json:"progress"`
	StartedAt    time.Time        `json:"started_at"`
	FinishedAt   *time.Time       `json:"finished_at,omitempty"`
	DeviceCode   *core.DeviceCode `json:"device_code,omitempty"`
	Result       any              `json:"result,omitempty"`
	Logs         []string         `json:"logs,omitempty"`
}

func (j *Job) Snapshot(withLogs bool) *JobSnapshot {
	j.mu.RLock()
	defer j.mu.RUnlock()
	snapshot := &JobSnapshot{
		ID:           j.ID,
		Kind:         j.Kind,
		Target:       j.Target,
		InstanceName: j.InstanceName,
		Status:       j.Status,
		Stage:        j.Stage,
		Message:      j.Message,
		Error:        j.Error,
		Progress:     j.Progress,
		StartedAt:    j.StartedAt,
		FinishedAt:   j.FinishedAt,
		DeviceCode:   j.DeviceCode,
		Result:       j.Result,
	}
	if withLogs {
		snapshot.Logs = append([]string(nil), j.logs...)
	}
	return snapshot
}

func (j *Job) publish() {
	if j.hub == nil {
		return
	}
	j.hub.Publish(Event{Type: "job", Job: j.Snapshot(false)})
}

func (j *Job) Update(stage, message string) {
	j.mu.Lock()
	if stage != "" {
		j.Stage = stage
	}
	if message != "" {
		j.Message = message
	}
	line := j.maybeStageLogLocked()
	j.mu.Unlock()
	j.publish()
	j.publishLog(line)
}

func (j *Job) Report(progress core.Progress) {
	j.mu.Lock()
	j.Progress = progress
	if progress.Stage != "" {
		j.Stage = progress.Stage
	}
	if progress.Message != "" {
		j.Message = progress.Message
	}
	line := j.maybeStageLogLocked()
	j.mu.Unlock()
	j.publish()
	j.publishLog(line)
}

func (j *Job) maybeStageLogLocked() string {
	stage := j.Stage
	message := j.Message
	if stage == "" {
		return ""
	}
	if stage == j.lastLoggedStage && message == j.lastLoggedMessage {
		return ""
	}
	if message == "" && stage == j.lastLoggedStage {
		return ""
	}
	j.lastLoggedStage = stage
	j.lastLoggedMessage = message
	line := "[" + stage + "]"
	if message != "" {
		line += " " + message
	}
	j.logs = append(j.logs, line)
	if len(j.logs) > maxLogLines {
		j.logs = j.logs[len(j.logs)-maxLogLines:]
	}
	return line
}

func (j *Job) publishLog(line string) {
	if line == "" || j.hub == nil {
		return
	}
	j.mu.RLock()
	snapshot := &JobSnapshot{ID: j.ID, InstanceName: j.InstanceName}
	j.mu.RUnlock()
	j.hub.Publish(Event{Type: "log", Job: snapshot, Line: line})
}

func (j *Job) Log(line string) {
	j.mu.Lock()
	j.logs = append(j.logs, line)
	if len(j.logs) > maxLogLines {
		j.logs = j.logs[len(j.logs)-maxLogLines:]
	}
	j.mu.Unlock()
	j.publishLog(line)
}

func (j *Job) SetDeviceCode(code *core.DeviceCode) {
	j.mu.Lock()
	j.DeviceCode = code
	j.mu.Unlock()
	if j.hub != nil {
		j.hub.Publish(Event{Type: "device_code", Job: &JobSnapshot{ID: j.ID}, Code: code})
	}
	j.publish()
}

func (j *Job) Cancel() {
	j.mu.RLock()
	cancel := j.cancel
	j.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

type Jobs struct {
	mu    sync.RWMutex
	jobs  map[string]*Job
	order []string
	hub   *Hub
}

func NewJobs(hub *Hub) *Jobs {
	return &Jobs{jobs: make(map[string]*Job), hub: hub}
}

func (js *Jobs) Start(kind, target, instanceName string, run func(ctx context.Context, job *Job) (any, error)) *Job {
	base, cancel := context.WithCancel(context.Background())
	job := &Job{
		ID:           newJobID(),
		Kind:         kind,
		Target:       target,
		InstanceName: instanceName,
		Status:       "queued",
		Stage:        "queued",
		StartedAt:    time.Now(),
		cancel:       cancel,
		hub:          js.hub,
	}

	js.mu.Lock()
	js.jobs[job.ID] = job
	js.order = append(js.order, job.ID)
	if len(js.order) > 100 {
		oldest := js.order[0]
		js.order = js.order[1:]
		delete(js.jobs, oldest)
	}
	js.mu.Unlock()

	go func() {
		job.mu.Lock()
		job.Status = "running"
		job.Stage = "start"
		job.mu.Unlock()
		job.publish()

		result, err := run(base, job)

		job.mu.Lock()
		now := time.Now()
		job.FinishedAt = &now
		if err != nil {
			if base.Err() != nil {
				job.Status = "cancelled"
				job.Error = "Cancelled"
			} else {
				job.Status = "failed"
				job.Error = err.Error()
			}
		} else {
			job.Status = "succeeded"
			job.Progress.Percent = 100
			job.Stage = "done"
			job.Message = ""
		}
		if result != nil {
			job.Result = result
		}
		job.mu.Unlock()
		job.publish()
		cancel()
	}()

	js.hub.Publish(Event{Type: "job", Job: job.Snapshot(false)})
	return job
}

func (js *Jobs) ActiveFor(instanceName string) bool {
	js.mu.RLock()
	jobs := make([]*Job, 0, len(js.jobs))
	for _, job := range js.jobs {
		jobs = append(jobs, job)
	}
	js.mu.RUnlock()
	for _, job := range jobs {
		job.mu.RLock()
		active := job.InstanceName == instanceName && (job.Status == "running" || job.Status == "queued")
		job.mu.RUnlock()
		if active {
			return true
		}
	}
	return false
}

func (js *Jobs) RenameInstance(previousName, instanceName string) {
	js.mu.RLock()
	jobs := make([]*Job, 0, len(js.jobs))
	for _, job := range js.jobs {
		jobs = append(jobs, job)
	}
	js.mu.RUnlock()
	for _, job := range jobs {
		job.mu.Lock()
		if job.InstanceName == previousName {
			job.InstanceName = instanceName
		}
		if job.Target == previousName {
			job.Target = instanceName
		}
		job.mu.Unlock()
	}
}

func (js *Jobs) Get(id string) (*Job, bool) {
	js.mu.RLock()
	defer js.mu.RUnlock()
	job, ok := js.jobs[id]
	return job, ok
}

func (js *Jobs) Snapshots(withLogs bool, limit int) []*JobSnapshot {
	js.mu.RLock()
	defer js.mu.RUnlock()
	if limit <= 0 || limit > len(js.order) {
		limit = len(js.order)
	}
	result := make([]*JobSnapshot, 0, limit)
	for index := len(js.order) - 1; index >= 0 && len(result) < limit; index-- {
		if job, ok := js.jobs[js.order[index]]; ok {
			result = append(result, job.Snapshot(withLogs))
		}
	}
	return result
}

func (js *Jobs) Cancel(id string) bool {
	job, ok := js.Get(id)
	if !ok {
		return false
	}
	job.Cancel()
	return true
}

func newJobID() string {
	buffer := make([]byte, 6)
	if _, err := rand.Read(buffer); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format("150405.000")))
	}
	return hex.EncodeToString(buffer)
}
