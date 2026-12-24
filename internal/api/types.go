package api

import "time"

type RegisterWorkerRequest struct {
	Name string `json:"name"`
	Hostname string `json:"hostname"`
	CPUCores int `json:"cpu_cores"`
	Slots int `json:"slots"`
}
type RegisterWorkerResponse struct { WorkerID string `json:"worker_id"` }
type HeartbeatRequest struct { WorkerID string `json:"worker_id"`; Slots int `json:"slots"` }
type SubmitJobRequest struct { Type string `json:"type"`; Tasks int `json:"tasks"`; SamplesPerTask int64 `json:"samples_per_task"` }
type SubmitJobResponse struct { JobID string `json:"job_id"`; TaskIDs []string `json:"task_ids"` }
type ClaimRequest struct { WorkerID string `json:"worker_id"` }
type ClaimResponse struct { Task *Task `json:"task"` }
type RenewRequest struct { WorkerID string `json:"worker_id"`; FencingToken int64 `json:"fencing_token"` }
type ResultRequest struct { WorkerID string `json:"worker_id"`; FencingToken int64 `json:"fencing_token"`; Result map[string]any `json:"result"` }
type FailRequest struct { WorkerID string `json:"worker_id"`; FencingToken int64 `json:"fencing_token"`; Error string `json:"error"` }
type Task struct {
	ID string `json:"id"`
	JobID string `json:"job_id"`
	Type string `json:"type"`
	Payload map[string]any `json:"payload"`
	WorkerID string `json:"worker_id"`
	FencingToken int64 `json:"fencing_token"`
	LeaseExpiresAt time.Time `json:"lease_expires_at"`
}
