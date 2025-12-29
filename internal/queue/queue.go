package queue

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	job "github.com/esmedley/go-k8s-practice/internal/jobs"
	"github.com/google/uuid"
)

type FileSystemJobStore struct {
	database *json.Encoder
	jobBoard job.JobBoard
}

func NewFileSystemJobStore(file *os.File) (*FileSystemJobStore, error) {
	err := initializeJobDBFile(file)

	if err != nil {
		return nil, fmt.Errorf("Problem initializing player database file, %v", err)
	}

	board, err := job.NewJobBoard(file)

	if err != nil {
		return nil, fmt.Errorf("Problem loading job store from file %s, %v", file.Name(), err)
	}

	return &FileSystemJobStore{
		database: json.NewEncoder(&tape{file}),
		jobBoard: board,
	}, nil
}

func initializeJobDBFile(file *os.File) error {
	file.Seek(0, io.SeekStart)

	info, err := file.Stat()

	if err != nil {
		return fmt.Errorf("Problem getting file info from file %s, %v", file.Name(), err)
	}

	if info.Size() == 0 {
		file.Write([]byte("[]"))
		file.Seek(0, io.SeekStart)
	}

	return nil
}

func (f *FileSystemJobStore) GetJobs() job.JobBoard {
	return f.jobBoard
}

func (f *FileSystemJobStore) GetJobStatus(id uuid.UUID) string { // TODO - rename to message/status in testing?
	job := f.jobBoard.Find(id)

	if job != nil {
		return job.Message
	}

	return ""
}

func (f *FileSystemJobStore) QueueJob(message string) uuid.UUID {
	newUUID := uuid.New()
	newJob := job.Job{Id: newUUID, Message: message}

	f.jobBoard = append(f.jobBoard, newJob)

	f.database.Encode(f.jobBoard)

	return newUUID
}
