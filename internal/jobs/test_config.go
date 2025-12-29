package jobs

import (
	"testing"

	"github.com/google/uuid"
)

type StubJobStore struct {
	Statuses map[uuid.UUID]string
	Jobs     []Job
}

func (s *StubJobStore) GetJobStatus(id uuid.UUID) string {
	status := s.Statuses[id]
	return status
}

func (s *StubJobStore) QueueJob(message string) uuid.UUID {
	id := uuid.New()
	s.Statuses[id] = message
	return id
}

func (s *StubJobStore) GetJobs() JobBoard {
	return s.Jobs
}

func AssertJobQueued(t testing.TB, store *StubJobStore, message string, id string) {
	t.Helper()

	if len(store.Statuses) != 1 {
		t.Fatalf("got %d calls to QueueJob want %d", len(store.Jobs), 1)
	}

	uuid, err := uuid.Parse(id)
	if err != nil {
		t.Errorf("Cannot parse Job UUID %q", id)
	}
	if store.Statuses[uuid] != message {
		t.Errorf("did not store correct messsage got %q want %q", store.Statuses[uuid], message)
	}
}
