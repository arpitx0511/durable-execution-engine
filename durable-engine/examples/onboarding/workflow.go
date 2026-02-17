package onboarding

import (
	"fmt"
	"time"

	"durable-engine/engine"
	"golang.org/x/sync/errgroup"
)

func Run(ctx *engine.Context, crashAt int) error {

	stepCount := 0

	// Step 1: Create employee record (sequential)
	_, err := engine.Step(ctx, "create_employee", func() (string, error) {
		stepCount++
		checkCrash(stepCount, crashAt)
		fmt.Println("Creating employee record...")
		time.Sleep(1 * time.Second)
		return "employee-id-123", nil
	})
	if err != nil {
		return err
	}

	// Step 2 & 3: Parallel provisioning
	g := new(errgroup.Group)

	g.Go(func() error {
		_, err := engine.Step(ctx, "provision_laptop", func() (string, error) {
			stepCount++
			checkCrash(stepCount, crashAt)
			fmt.Println("Provisioning laptop...")
			time.Sleep(2 * time.Second)
			return "laptop-issued", nil
		})
		return err
	})

	g.Go(func() error {
		_, err := engine.Step(ctx, "provision_access", func() (string, error) {
			stepCount++
			checkCrash(stepCount, crashAt)
			fmt.Println("Provisioning system access...")
			time.Sleep(2 * time.Second)
			return "access-granted", nil
		})
		return err
	})

	if err := g.Wait(); err != nil {
		return err
	}

	// Step 4: Send welcome email
	_, err = engine.Step(ctx, "send_email", func() (string, error) {
		stepCount++
		checkCrash(stepCount, crashAt)
		fmt.Println("Sending welcome email...")
		time.Sleep(1 * time.Second)
		return "email-sent", nil
	})

	return err
}

func checkCrash(current, crashAt int) {
	if crashAt == current {
		fmt.Println("💥 Simulating crash here")
		panic("simulated crash")
	}
}
