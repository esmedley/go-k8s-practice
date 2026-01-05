package internal

import (
	"fmt"
	"os"
	"testing"
	"time"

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
	datePosted := time.Now().Format("2006-01-02 15:04:05")
	status := "queued"

	tmpFileString := fmt.Sprintf(`[
			{"Id": "%s", "Message": "%s", "DatePosted": "%s", "Status": "%s"},
			{"Id": "%s", "Message": "%s", "DatePosted": "%s", "Status": "%s"}
		]`, uuid1, message1, datePosted, status, uuid2, message2, datePosted, status)

	t.Run("Job board", func(t *testing.T) {
		database, cleanDatabase := createTempFile(t, tmpFileString)
		defer cleanDatabase()

		store, err := NewFileSystemJobStore(database)

		assertNoError(t, err)

		got := store.GetJobs()

		want := []Job{
			{Id: uuid1, Message: message1, DatePosted: datePosted, Status: status},
			{Id: uuid2, Message: message2, DatePosted: datePosted, Status: status},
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
		assertJobStatusEquals(t, got, "queued")
	})

	t.Run("Queue new job", func(t *testing.T) {
		database, cleanDatabase := createTempFile(t, tmpFileString)
		defer cleanDatabase()

		store, err := NewFileSystemJobStore(database)

		assertNoError(t, err)

		id := store.QueueJob(message1)

		got := store.GetJobStatus(id)
		assertJobStatusEquals(t, got, "queued") // TODO - Test that the status is started or something and that message matches?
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

func assertJobStatusEquals(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %s want %s", got, want)
	}
}
