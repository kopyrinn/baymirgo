package entities

import (
	"time"
)

// RepairResult represents the result of a repair
type RepairResult string

const (
	RepairSuccess RepairResult = "success"
	RepairFail    RepairResult = "fail"
)

// RepairHistory represents the history of repairs for a machine
type RepairHistory struct {
	ID                  int64        `json:"id" db:"id"`
	MachineID           int64        `json:"machine_id" db:"machine_id"`
	EngineerID          int64        `json:"engineer_id" db:"engineer_id"`
	RequestID           int64        `json:"request_id" db:"request_id"`
	ProblemDescription  string       `json:"problem_description" db:"problem_description"`
	SolutionDescription string       `json:"solution_description" db:"solution_description"`
	Result              RepairResult `json:"result" db:"result"`
	CreatedAt           time.Time    `json:"created_at" db:"created_at"`

	// Related entities (loaded separately)
	Machine  *Machine `json:"machine,omitempty"`
	Engineer *User    `json:"engineer,omitempty"`
	Request  *Request `json:"request,omitempty"`
}

// IsSuccessful checks if repair was successful
func (rh *RepairHistory) IsSuccessful() bool {
	return rh.Result == RepairSuccess
}

// IsFailed checks if repair failed
func (rh *RepairHistory) IsFailed() bool {
	return rh.Result == RepairFail
}
