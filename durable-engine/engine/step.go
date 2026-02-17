package engine

import (
	"encoding/json"
	"fmt"
	"time"
)


func Step[T any](ctx *Context, id string, fn func() (T, error)) (T, error) {

	var zero T

	seq := ctx.NextSeq()
	key := fmt.Sprintf("%s#%d", id, seq)

	// check existing
	var status string
	var output string

	err := ctx.DB.QueryRow(
		`SELECT status, output FROM steps WHERE workflow_id=? AND step_key=?`,
		ctx.WorkflowID, key,
	).Scan(&status, &output)

	if err == nil && status == "DONE" {
		var result T
		json.Unmarshal([]byte(output), &result)
		return result, nil
	}

	// mark in progress
	_, _ = ctx.DB.Exec(
		`INSERT OR REPLACE INTO steps(workflow_id, step_key, status) VALUES (?, ?, ?)`,
		ctx.WorkflowID, key, "IN_PROGRESS",
	)

	result, err := fn()
	if err != nil {
		return zero, err
	}

	data, _ := json.Marshal(result)

	// retry loop for SQLITE_BUSY
	for i := 0; i < 5; i++ {
		_, err = ctx.DB.Exec(
			`UPDATE steps SET status=?, output=? WHERE workflow_id=? AND step_key=?`,
			"DONE", string(data), ctx.WorkflowID, key,
		)
		if err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	return result, err
}
