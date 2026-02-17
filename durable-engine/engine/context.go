package engine

import (
	"database/sql"
	"sync"
)

type Context struct {
	WorkflowID string
	Seq        int
	DB         *sql.DB
	Mu         sync.Mutex
}

func NewContext(workflowID string, db *sql.DB) *Context {
	return &Context{
		WorkflowID: workflowID,
		DB:         db,
	}
}

func (c *Context) NextSeq() int {
    c.Mu.Lock()
    defer c.Mu.Unlock()
    c.Seq++
    return c.Seq
}