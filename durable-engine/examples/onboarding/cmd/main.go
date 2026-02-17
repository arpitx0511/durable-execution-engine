package main

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"durable-engine/engine"
	"durable-engine/examples/onboarding"

	_ "modernc.org/sqlite"

)
func main() {

	crashAt := 0
	if len(os.Args) > 1 {
		v, _ := strconv.Atoi(os.Args[1])
		crashAt = v
	}

	db, err := sql.Open("sqlite", "workflow.db")
	if err != nil {
		panic(err)
	}

	engine.InitDB(db)

	ctx := engine.NewContext("employee-onboarding", db)

	fmt.Println("🚀 Starting workflow")

	err = onboarding.Run(ctx, crashAt)
	if err != nil {
		fmt.Println("Workflow error:", err)
		return
	}

	fmt.Println("✅ Workflow completed")
}
