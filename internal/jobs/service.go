package jobs

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type GenericJobStore interface {
	GetJobStatus(id uuid.UUID) string
	QueueJob(message string) uuid.UUID
	GetJobs() JobBoard
}

type Job struct {
	Id      uuid.UUID
	Message string
	// TODO - DatePosted timestamp
}

type JobServer struct {
	store GenericJobStore
	http.Handler
}

func NewJobServer(store GenericJobStore) *JobServer {
	j := new(JobServer)
	j.store = store

	router := http.NewServeMux()
	router.Handle("/board", http.HandlerFunc(j.boardHandler))
	router.Handle("/jobs/", http.HandlerFunc(j.jobsHandler))

	j.Handler = router
	return j
}

func (j *JobServer) boardHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(j.store.GetJobs())
}

func (j *JobServer) jobsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		defer r.Body.Close()
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Can't read body", http.StatusBadRequest)
			log.Fatal(err)
		}
		message := string(bodyBytes)
		j.queueJob(w, message)
	case http.MethodGet:
		jobString := strings.TrimPrefix(r.URL.Path, "/jobs/")
		job, err := uuid.Parse(jobString)
		if err != nil {
			http.Error(w, "Cannot parse Job UUID", http.StatusBadRequest)
		}
		j.getJobStatus(w, job)
	}
}

func (j *JobServer) getJobStatus(w http.ResponseWriter, job uuid.UUID) {
	status := j.store.GetJobStatus(job)

	if status == "" {
		w.WriteHeader(http.StatusNotFound)
	}

	fmt.Fprint(w, status)
}

func (j *JobServer) queueJob(w http.ResponseWriter, message string) {
	id := j.store.QueueJob(message)
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprint(w, id)
}
