package internal

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPOSTSubmitJob(t *testing.T) {
	store := StubJobStore{
		map[uuid.UUID]string{},
		nil,
	}
	server := NewJobServer(&store)

	t.Run("add job to queue on POST", func(t *testing.T) {
		messageBytes := bytes.NewReader([]byte("Test message for job"))

		request, _ := http.NewRequest(http.MethodPost, "/jobs/", messageBytes)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)
		id := response.Body.String()

		assertStatus(t, response.Code, http.StatusAccepted)
		AssertJobQueued(t, &store, "queued", id)
	})
}

func TestPOSTCompleteJob(t *testing.T) {
	store := StubJobStore{
		map[uuid.UUID]string{},
		nil,
	}
	server := NewJobServer(&store)

	t.Run("complete job in queue on POST", func(t *testing.T) {
		uuid1 := uuid.New()
		request, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/jobs/complete/%s", uuid1), nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)
		id := response.Body.String()

		assertStatus(t, response.Code, http.StatusAccepted)
		AssertJobQueued(t, &store, "completed", id)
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

func TestGETNextJob(t *testing.T) {
	uuid1 := uuid.New()
	uuid2 := uuid.New()
	store := StubJobStore{
		map[uuid.UUID]string{
			uuid1: "completed",
			uuid2: "queued",
		},
		nil,
	}
	server := NewJobServer(&store)

	t.Run("return Job 1 status", func(t *testing.T) {
		datePosted := time.Now().Format("2006-01-02 15:04:05")
		// wantedJob := Job{uuid1, "Test message 1", datePosted, "running"}
		wantedJobString := fmt.Sprintf(`{"Id": "%s", "Message": "Test message 1", "DatePosted": "%s", "Status": "running"}`, uuid1, datePosted)

		request, _ := http.NewRequest(http.MethodGet, "/jobs/", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatus(t, response.Code, http.StatusOK)
		assertResponseBody(t, response.Body.String(), wantedJobString)
	})
}

func TestJobBoard(t *testing.T) {
	t.Run("Returns job board as JSON", func(t *testing.T) {
		uuid1 := uuid.New()
		uuid2 := uuid.New()
		wantedJobBoard := []Job{
			{uuid1, "Test message 1", time.Now().Format("2006-01-02 15:04:05"), "running"},
			{uuid2, "Test message 2", time.Now().Format("2006-01-02 15:04:05"), "completed"},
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

func getJobBoardFromResponse(t testing.TB, body io.Reader) []Job {
	t.Helper()
	board, err := NewJobBoard(body)

	if err != nil {
		t.Fatalf("Unable to parse response from server %q into slice of Job, '%v'", body, err)
	}

	return board
}
