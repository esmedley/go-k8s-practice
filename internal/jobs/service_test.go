package jobs

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func TestPOSTSubmitJob(t *testing.T) {
	store := StubJobStore{
		map[uuid.UUID]string{},
		nil,
	}
	server := NewJobServer(&store)

	t.Run("add job to queue on POST", func(t *testing.T) {
		message := "Test message for job"

		request, _ := http.NewRequest(http.MethodPost, "/jobs/", bytes.NewReader([]byte(message)))
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)
		id := response.Body.String()

		assertStatus(t, response.Code, http.StatusAccepted)
		AssertJobQueued(t, &store, message, id)
	})
}

func TestGETJobStatus(t *testing.T) {
	uuid1 := uuid.New()
	uuid2 := uuid.New()
	uuid3 := uuid.New()
	store := StubJobStore{
		map[uuid.UUID]string{
			uuid1: "completed",
			uuid2: "running",
		},
		nil,
	}
	server := NewJobServer(&store)

	t.Run("return Job 1 status", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/jobs/%s", uuid1), nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t, response.Code, http.StatusOK)
		assertResponseBody(t, response.Body.String(), "completed")
	})

	t.Run("return Job 2 status", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/jobs/%s", uuid2), nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t, response.Code, http.StatusOK)
		assertResponseBody(t, response.Body.String(), "running")
	})

	t.Run("return 404 on missing jobs", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/jobs/%s", uuid3), nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t, response.Code, http.StatusNotFound)
	})

	t.Run("return 400 on bad job request", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/jobs/%s", "1"), nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t, response.Code, http.StatusBadRequest)
	})
}

func TestJobBoard(t *testing.T) {
	t.Run("Returns job board as JSON", func(t *testing.T) {
		uuid1 := uuid.New()
		uuid2 := uuid.New()
		wantedJobBoard := []Job{
			{uuid1, "Test message 1"},
			{uuid2, "Test message 2"},
		}

		store := StubJobStore{nil, wantedJobBoard}
		server := NewJobServer(&store)

		request, _ := http.NewRequest(http.MethodGet, "/board", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := getJobBoardFromResponse(t, response.Body)

		assertStatus(t, response.Code, http.StatusOK)
		assertJobBoard(t, got, wantedJobBoard)
		assertContentType(t, response, "application/json")
	})
}

func assertContentType(t testing.TB, response *httptest.ResponseRecorder, want string) {
	t.Helper()
	if response.Header().Get("content-type") != want {
		t.Errorf("Response did not have content-type of %s, got %v", want, response.Result().Header)
	}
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

func assertJobBoard(t testing.TB, got, want []Job) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func getJobBoardFromResponse(t testing.TB, body io.Reader) []Job {
	t.Helper()
	board, err := NewJobBoard(body)

	if err != nil {
		t.Fatalf("Unable to parse response from server %q into slice of Job, '%v'", body, err)
	}

	return board
}
