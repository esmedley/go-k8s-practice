package internal

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

type StubJobStore struct {
	Statuses map[uuid.UUID]string
	// DatesPosted map[uuid.UUID]string
	Jobs []Job
}

func (s *StubJobStore) CompleteJob(id uuid.UUID) {
	s.Statuses[id] = "completed"
}

func (s *StubJobStore) GetNextJob() Job {

}

func (s *StubJobStore) GetJobStatus(id uuid.UUID) string {
	status := s.Statuses[id]
	return status
}

func (s *StubJobStore) QueueJob(message string) uuid.UUID {
	id := uuid.New()
	status := "queued"
	s.Jobs = append(s.Jobs, Job{Id: id, Message: message, DatePosted: time.Now().Format("2006-01-02 15:04:05"), Status: status})
	s.Statuses[id] = status
	return id
}

func (s *StubJobStore) GetJobs() JobBoard {
	return s.Jobs
}

func AssertJobQueued(t testing.TB, store *StubJobStore, status string, id string) {
	t.Helper()

	if len(store.Statuses) != 1 {
		t.Fatalf("got %d calls to QueueJob want %d", len(store.Jobs), 1)
	}

	uuid, err := uuid.Parse(id)
	if err != nil {
		t.Errorf("Cannot parse Job UUID %q", id)
	}
	if store.Statuses[uuid] != status {
		t.Errorf("did not store correct status got %q want %q", store.Statuses[uuid], status)
	}
}

func assertJobBoard(t testing.TB, got, want []Job) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
