package jobs

import (
	"fmt"
	"net/http"
	"strings"
)

type GenericJobStore interface {
	GetJobStatus(id string) string
	QueueJob(message string)
}

type Job struct {
	Id      string
	Message string
}

type JobServer struct {
	store GenericJobStore
	http.Handler
}

func NewJobServer(store GenericJobStore) *JobServer {
	j := new(JobServer)
	j.store = store

	router := http.NewServeMux()
	router.Handle("/jobs", http.HandlerFunc(j.jobsHandler))

	j.Handler = router
	return j
}

func (j *JobServer) jobsHandler(w http.ResponseWriter, r *http.Request) {
	job := strings.TrimPrefix(r.URL.Path, "/jobs")

	switch r.Method {
	case http.MethodPost:
		j.queueJob(w, job)
	case http.MethodGet:
		j.getJobStatus(w, job)
	}
}

func (j *JobServer) getJobStatus(w http.ResponseWriter, job string) {
	status := j.store.GetJobStatus(job)

	if status == "" {
		w.WriteHeader(http.StatusNotFound)
	}

	fmt.Fprint(w, status)
}

func (j *JobServer) queueJob(w http.ResponseWriter, job string) {
	j.store.QueueJob(job)
	w.WriteHeader(http.StatusAccepted)
}
