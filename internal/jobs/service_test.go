package jobs

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type StubJobStore struct {
	Jobs map[string]string
}

func (s *StubJobStore) GetJobStatus(id string) string {
	panic("unimplemented")
}

func (s *StubJobStore) QueueJob(message string) {
	panic("unimplemented")
}

func TestPOSTSubmitJob(t *testing.T) {

}

func TestGETJobStatus(t *testing.T) {
	store := StubJobStore{
		map[string]string{
			"1": "completed",
			"2": "running",
		},
	}
	server := NewJobServer(&store)
	t.Run("return Job status", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, "/jobs/1", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t, response.Code, http.StatusOK)
		assertResponseBody(t, response.Body.String(), "completed")
	})
}

func assertStatus(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("Did not receive correct response status, got %d want %d", got, want)
	}
}

func assertResponseBody(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("Did not receive correct response body, got %q want %q", got, want)
	}
}
