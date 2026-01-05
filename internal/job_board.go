package internal

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/google/uuid"
)

type JobBoard []Job

func (b JobBoard) Find(id uuid.UUID) *Job {
	for i, j := range b {
		if j.Id == id {
			return &b[i]
		}
	}
	return nil
}

func (b JobBoard) FindNext() *Job {
	// TODO - sort when queue or status update and always get jobBoard[0]?
	// or instead just assume time order is correct (maybe use heap instead?)
	// and maybe also move completed to end of array and always get jb[0]?
}

func NewJobBoard(rdr io.Reader) (JobBoard, error) {
	var jobBoard []Job
	err := json.NewDecoder(rdr).Decode(&jobBoard)

	if err != nil {
		err = fmt.Errorf("Problem parsing job board, %v", err)
	}

	return jobBoard, err
}
