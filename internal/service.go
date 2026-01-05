package internal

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
	GetNextJob() Job
	CompleteJob(id uuid.UUID)
}

type Job struct {
	Id         uuid.UUID
	Message    string
	DatePosted string
	Status     string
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
	router.Handle("GET /jobs/", http.HandlerFunc(j.getNextJobHandler))
	router.Handle("GET /jobs/{id}", http.HandlerFunc(j.getJobStatusHandler))
	router.Handle("POST /jobs/", http.HandlerFunc(j.queueJobHandler))
	router.Handle("POST /jobs/complete/{id}", http.HandlerFunc(j.completeJobHandler))

	j.Handler = router
	return j
}

func (j *JobServer) boardHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(j.store.GetJobs())
}

func (j *JobServer) getJobStatusHandler(w http.ResponseWriter, r *http.Request) {
	jobString := strings.TrimPrefix(r.URL.Path, "/jobs/")
	job, err := uuid.Parse(jobString)
	if err != nil {
		http.Error(w, "Cannot parse Job UUID", http.StatusBadRequest)
	}

	status := j.store.GetJobStatus(job)

	if status == "" {
		w.WriteHeader(http.StatusNotFound)
	}

	fmt.Fprint(w, status)
}

func (j *JobServer) getNextJobHandler(w http.ResponseWriter, r *http.Request) {
	nextJob := j.store.GetNextJob()
	fmt.Fprint(w, nextJob)
}

func (j *JobServer) queueJobHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Can't read body", http.StatusBadRequest)
		log.Fatal(err)
	}
	message := string(bodyBytes)

	id := j.store.QueueJob(message)

	w.WriteHeader(http.StatusAccepted)
	fmt.Fprint(w, id)
}

func (j *JobServer) completeJobHandler(w http.ResponseWriter, r *http.Request) {
	jobString := strings.TrimPrefix(r.URL.Path, "/jobs/complete/")
	job, err := uuid.Parse(jobString)
	if err != nil {
		http.Error(w, "Cannot parse Job UUID", http.StatusBadRequest)
	}

	j.store.CompleteJob(job)

	w.WriteHeader(http.StatusAccepted)
}
