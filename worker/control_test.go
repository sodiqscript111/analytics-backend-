package worker

import (
	"context"
	"testing"
	"time"
)

func TestLoopControl_PauseResume(t *testing.T) {
	control := NewLoopControl()

	if control.IsPaused() {
		t.Error("expected not paused initially")
	}

	control.Pause()
	if !control.IsPaused() {
		t.Error("expected paused after Pause()")
	}

	control.Resume()
	if control.IsPaused() {
		t.Error("expected not paused after Resume()")
	}
}

func TestLoopControl_WaitIfPaused_Resume(t *testing.T) {
	control := NewLoopControl()
	control.Pause()

	ctx := context.Background()
	done := make(chan error, 1)

	go func() {
		done <- control.WaitIfPaused(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	control.Resume()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("WaitIfPaused did not return after Resume")
	}
}

func TestLoopControl_WaitIfPaused_ContextCanceled(t *testing.T) {
	control := NewLoopControl()
	control.Pause()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- control.WaitIfPaused(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != context.Canceled {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("WaitIfPaused did not return after context cancel")
	}
}

func TestSleepContext_ZeroDuration(t *testing.T) {
	ctx := context.Background()
	err := sleepContext(ctx, 0)
	if err != nil {
		t.Errorf("expected no error for zero duration, got %v", err)
	}
}

func TestSleepContext_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- sleepContext(ctx, 1*time.Second)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != context.Canceled {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("sleepContext did not return after context cancel")
	}
}

func TestSleepContext_NormalCompletion(t *testing.T) {
	ctx := context.Background()
	start := time.Now()
	err := sleepContext(ctx, 100*time.Millisecond)
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if elapsed < 50*time.Millisecond {
		t.Errorf("expected sleep to take at least 50ms, took %v", elapsed)
	}
}
