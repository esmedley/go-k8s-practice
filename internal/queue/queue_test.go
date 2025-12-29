package queue

import (
	"fmt"
	"os"
	"reflect"
	"testing"

	job "github.com/esmedley/go-k8s-practice/internal/jobs"
	"github.com/google/uuid"
)

func createTempFile(t testing.TB, initialData string) (*os.File, func()) {
	t.Helper()

	tmpFile, err := os.CreateTemp("", "db")

	if err != nil {
		t.Fatalf("Could not create temp file %v", err)
	}

	tmpFile.Write([]byte(initialData))

	removeFile := func() {
		os.Remove(tmpFile.Name())
	}

	return tmpFile, removeFile
}

func TestJobQueueStore(t *testing.T) {
	uuid1 := uuid.New()
	uuid2 := uuid.New()
	message1 := "Test message in database 1"
	message2 := "Test message in database 2"
	tmpFileString := fmt.Sprintf(`[
			{"Id": "%s", "Message": "%s"},
			{"Id": "%s", "Message": "%s"}
		]`, uuid1, message1, uuid2, message2)
	t.Run("Job board", func(t *testing.T) {
		database, cleanDatabase := createTempFile(t, tmpFileString)
		defer cleanDatabase()

		store, err := NewFileSystemJobStore(database)

		assertNoError(t, err)

		got := store.GetJobs()

		want := []job.Job{
			{Id: uuid1, Message: message1},
			{Id: uuid2, Message: message2},
		}

		assertJobBoard(t, got, want)

		got = store.GetJobs()
		assertJobBoard(t, got, want)
	})

	t.Run("Get job status", func(t *testing.T) {
		database, cleanDatabase := createTempFile(t, tmpFileString)
		defer cleanDatabase()

		store, err := NewFileSystemJobStore(database)

		assertNoError(t, err)

		got := store.GetJobStatus(uuid1)
		assertJobStatusEquals(t, got, message1)
	})

	t.Run("Queue new job", func(t *testing.T) {
		database, cleanDatabase := createTempFile(t, tmpFileString)
		defer cleanDatabase()

		store, err := NewFileSystemJobStore(database)

		assertNoError(t, err)

		id := store.QueueJob(message1)

		got := store.GetJobStatus(id)
		assertJobStatusEquals(t, got, message1) // Test that the status is started or something and that message matches?
	})

	t.Run("Works with an empty file", func(t *testing.T) {
		database, cleanDatabase := createTempFile(t, tmpFileString)
		defer cleanDatabase()

		_, err := NewFileSystemJobStore(database)

		assertNoError(t, err)
	})
}

func assertNoError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}
}

func assertJobBoard(t testing.TB, got, want []job.Job) { // TODO - import function from job
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func assertJobStatusEquals(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %s want %s", got, want)
	}
}
