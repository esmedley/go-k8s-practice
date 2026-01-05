package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
)

type FileSystemJobStore struct {
	database *json.Encoder
	jobBoard JobBoard
}

func NewFileSystemJobStore(file *os.File) (*FileSystemJobStore, error) {
	err := initializeJobDBFile(file)

	if err != nil {
		return nil, fmt.Errorf("Problem initializing player database file, %v", err)
	}

	board, err := NewJobBoard(file)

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

func (f *FileSystemJobStore) GetJobs() JobBoard {
	return f.jobBoard
}

func (f *FileSystemJobStore) GetJobStatus(id uuid.UUID) string { // TODO - rename to message/status in testing?
	job := f.jobBoard.Find(id)

	if job != nil {
		return job.Status
	}

	return ""
}

func (f *FileSystemJobStore) GetNextJob() Job {
	job := f.jobBoard.FindNext()
}

func (f *FileSystemJobStore) QueueJob(message string) uuid.UUID {
	newUUID := uuid.New()
	newJob := Job{Id: newUUID, Message: message, DatePosted: time.Now().Format("2006-01-02 15:04:05"), Status: "queued"}

	f.jobBoard = append(f.jobBoard, newJob)

	f.database.Encode(f.jobBoard)

	return newUUID
}

func (f *FileSystemJobStore) CompleteJob(id uuid.UUID) {
	job := f.jobBoard.Find(id)

	if job != nil {
		job.Status = "completed"
	} else {
		fmt.Errorf("Problem completing job, %s", id)
	}

	f.database.Encode(f.jobBoard)
}
