package jobs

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

func NewJobBoard(rdr io.Reader) (JobBoard, error) {
	var jobBoard []Job
	err := json.NewDecoder(rdr).Decode(&jobBoard)

	if err != nil {
		err = fmt.Errorf("Problem parsing job board, %v", err)
	}

	return jobBoard, err
}
