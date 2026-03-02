package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// Job represents a monitored cron job
type Job struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Command     string    `json:"command"`
	Schedule    string    `json:"schedule"`
	Enabled    bool      `json:"enabled"`
	LastRun    time.Time `json:"last_run,omitempty"`
	LastStatus string    `json:"last_status"`
	DurationMs int64     `json:"duration_ms"`
	CreatedAt  time.Time `json:"created_at"`
}

// Execution represents a job execution record
type Execution struct {
	ID          string    `json:"id"`
	JobID       string    `json:"job_id"`
	Status      string    `json:"status"`
	Output      string    `json:"output"`
	Error       string    `json:"error,omitempty"`
	DurationMs  int64     `json:"duration_ms"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at"`
}

// InitDB initializes the SQLite database
func InitDB(path string) error {
	var err error
	db, err = sql.Open("sqlite3", path)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS jobs (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			command TEXT NOT NULL,
			schedule TEXT NOT NULL,
			enabled INTEGER DEFAULT 1,
			last_run TEXT,
			last_status TEXT,
			duration_ms INTEGER DEFAULT 0,
			created_at TEXT NOT NULL
		);
		
		CREATE TABLE IF NOT EXISTS executions (
			id TEXT PRIMARY KEY,
			job_id TEXT NOT NULL,
			status TEXT NOT NULL,
			output TEXT,
			error TEXT,
			duration_ms INTEGER DEFAULT 0,
			started_at TEXT NOT NULL,
			completed_at TEXT NOT NULL,
			FOREIGN KEY (job_id) REFERENCES jobs(id)
		);
		
		CREATE INDEX IF NOT EXISTS idx_executions_job_id ON executions(job_id);
	`)
	return err
}

// UUID generation (simple)
func generateID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), os.Getpid())
}

// Handlers

func listJobs(c *gin.Context) {
	rows, err := db.Query("SELECT id, name, command, schedule, enabled, last_run, last_status, duration_ms, created_at FROM jobs")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var j Job
		var lastRun, createdAt string
		err := rows.Scan(&j.ID, &j.Name, &j.Command, &j.Schedule, &j.Enabled, &lastRun, &j.LastStatus, &j.DurationMs, &createdAt)
		if err != nil {
			continue
		}
		if lastRun != "" {
			j.LastRun, _ = time.Parse(time.RFC3339, lastRun)
		}
		j.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		jobs = append(jobs, j)
	}
	c.JSON(http.StatusOK, jobs)
}

func addJob(c *gin.Context) {
	var input struct {
		Name     string `json:"name" binding:"required"`
		Command  string `json:"command" binding:"required"`
		Schedule string `json:"schedule" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := generateID()
	createdAt := time.Now().Format(time.RFC3339)

	_, err := db.Exec(
		"INSERT INTO jobs (id, name, command, schedule, enabled, created_at) VALUES (?, ?, ?, ?, 1, ?)",
		id, input.Name, input.Command, input.Schedule, createdAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Job added"})
}

func deleteJob(c *gin.Context) {
	id := c.Param("id")

	// Delete executions first
	db.Exec("DELETE FROM executions WHERE job_id = ?", id)
	db.Exec("DELETE FROM jobs WHERE id = ?", id)

	c.JSON(http.StatusOK, gin.H{"message": "Job deleted"})
}

func runJob(c *gin.Context) {
	id := c.Param("id")

	var job Job
	err := db.QueryRow("SELECT id, name, command FROM jobs WHERE id = ?", id).Scan(&job.ID, &job.Name, &job.Command)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// Record execution start
	execID := generateID()
	startedAt := time.Now()

	// Run the command
	cmd := exec.Command("sh", "-c", job.Command)
	output, err := cmd.CombinedOutput()

	completedAt := time.Now()
	durationMs := completedAt.Sub(startedAt).Milliseconds()

	status := "success"
	errMsg := ""
	if err != nil {
		status = "failed"
		errMsg = err.Error()
	}

	// Record execution
	db.Exec(
		"INSERT INTO executions (id, job_id, status, output, error, duration_ms, started_at, completed_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		execID, id, status, string(output), errMsg, durationMs, startedAt.Format(time.RFC3339), completedAt.Format(time.RFC3339),
	)

	// Update job last run
	db.Exec(
		"UPDATE jobs SET last_run = ?, last_status = ?, duration_ms = ? WHERE id = ?",
		completedAt.Format(time.RFC3339), status, durationMs, id,
	)

	c.JSON(http.StatusOK, gin.H{
		"id":          execID,
		"status":      status,
		"output":      string(output),
		"duration_ms":  durationMs,
		"completed_at": completedAt,
	})
}

func listExecutions(c *gin.Context) {
	jobID := c.Query("job_id")

	var rows *sql.Rows
	var err error

	if jobID != "" {
		rows, err = db.Query("SELECT id, job_id, status, output, error, duration_ms, started_at, completed_at FROM executions WHERE job_id = ? ORDER BY started_at DESC LIMIT 100", jobID)
	} else {
		rows, err = db.Query("SELECT id, job_id, status, output, error, duration_ms, started_at, completed_at FROM executions ORDER BY started_at DESC LIMIT 100")
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var executions []Execution
	for rows.Next() {
		var e Execution
		var startedAt, completedAt string
		err := rows.Scan(&e.ID, &e.JobID, &e.Status, &e.Output, &e.Error, &e.DurationMs, &startedAt, &completedAt)
		if err != nil {
			continue
		}
		e.StartedAt, _ = time.Parse(time.RFC3339, startedAt)
		e.CompletedAt, _ = time.Parse(time.RFC3339, completedAt)
		executions = append(executions, e)
	}
	c.JSON(http.StatusOK, executions)
}

func getJobStatus(c *gin.Context) {
	rows, err := db.Query(`
		SELECT j.id, j.name, j.command, j.schedule, j.enabled, j.last_run, j.last_status, j.duration_ms, j.created_at,
			(SELECT COUNT(*) FROM executions WHERE job_id = j.id AND status = 'failed') as fail_count,
			(SELECT COUNT(*) FROM executions WHERE job_id = j.id) as total_runs
		FROM jobs j
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type JobStatus struct {
		Job        Job   `json:"job"`
		FailCount  int   `json:"fail_count"`
		TotalRuns int   `json:"total_runs"`
	}

	var statuses []JobStatus
	for rows.Next() {
		var j Job
		var lastRun, createdAt string
		var failCount, totalRuns int
		err := rows.Scan(&j.ID, &j.Name, &j.Command, &j.Schedule, &j.Enabled, &lastRun, &j.LastStatus, &j.DurationMs, &createdAt, &failCount, &totalRuns)
		if err != nil {
			continue
		}
		if lastRun != "" {
			j.LastRun, _ = time.Parse(time.RFC3339, lastRun)
		}
		j.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		statuses = append(statuses, JobStatus{Job: j, FailCount: failCount, TotalRuns: totalRuns})
	}
	c.JSON(http.StatusOK, statuses)
}

func healthCheck(c *gin.Context) {
	// Check for jobs that haven't run in expected time
	rows, err := db.Query(`
		SELECT id, name, last_run, schedule FROM jobs 
		WHERE enabled = 1 AND (last_run IS NULL OR last_status = 'failed')
	`)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"healthy": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	var issues []map[string]string
	for rows.Next() {
		var id, name, lastRun, schedule string
		rows.Scan(&id, &name, &lastRun, &schedule)
		issue := map[string]string{
			"job_id":   id,
			"name":     name,
			"schedule": schedule,
			"issue":    "Job hasn't run or last run failed",
		}
		if lastRun == "" {
			issue["issue"] = "Job has never run"
		}
		issues = append(issues, issue)
	}

	healthy := len(issues) == 0
	c.JSON(http.StatusOK, gin.H{
		"healthy": healthy,
		"issues":  issues,
	})
}

func main() {
	// Flags
	port := flag.Int("port", 8080, "Server port")
	dbPath := flag.String("db", "./data/cronguard.db", "Database path")
	flag.Parse()

	// Create data directory
	dir := strings.TrimSuffix(*dbPath, "/cronguard.db")
	os.MkdirAll(dir, 0755)

	// Initialize database
	if err := InitDB(*dbPath); err != nil {
		log.Fatal("Failed to init database:", err)
	}
	defer db.Close()

	// Setup Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":    "CronGuard",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	// API routes
	api := r.Group("/api")
	{
		api.GET("/jobs", listJobs)
		api.POST("/jobs", addJob)
		api.DELETE("/jobs/:id", deleteJob)
		api.POST("/jobs/:id/run", runJob)
		api.GET("/jobs/:id/status", getJobStatus)
		api.GET("/executions", listExecutions)
		api.GET("/health", healthCheck)
	}

	// Start server
	addr := fmt.Sprintf(":%d", *port)
	log.Printf("CronGuard starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal("Server error:", err)
	}
}
