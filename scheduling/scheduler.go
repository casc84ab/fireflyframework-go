package scheduling

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Trigger reports the next time a Task should run, given the current
// wall-clock time.
type Trigger interface {
	Next(now time.Time) time.Time
}

// CronTrigger fires according to a parsed [CronExpr].
type CronTrigger struct{ Expr *CronExpr }

// Next implements [Trigger].
func (c CronTrigger) Next(now time.Time) time.Time { return c.Expr.Next(now) }

// FixedRateTrigger fires every Period from a fixed Start anchor —
// schedule slips when a previous run is slow.
type FixedRateTrigger struct {
	Start  time.Time
	Period time.Duration
}

// Next implements [Trigger].
func (f FixedRateTrigger) Next(now time.Time) time.Time {
	if f.Period <= 0 {
		return now.Add(time.Second)
	}
	if now.Before(f.Start) {
		return f.Start
	}
	elapsed := now.Sub(f.Start)
	steps := int64(elapsed/f.Period) + 1
	return f.Start.Add(time.Duration(steps) * f.Period)
}

// FixedDelayTrigger fires `Delay` after the previous run finished.
// `lastRun` is the most-recent finish time; nil for initial dispatch.
type FixedDelayTrigger struct {
	Delay   time.Duration
	lastRun time.Time
}

// Next implements [Trigger].
func (f *FixedDelayTrigger) Next(now time.Time) time.Time {
	if f.lastRun.IsZero() {
		return now
	}
	return f.lastRun.Add(f.Delay)
}

// Task is the unit of scheduled work.
type Task struct {
	Name    string
	Trigger Trigger
	Run     func(ctx context.Context) error
}

// Scheduler runs registered [Task]s. Use [New] then [Register] then
// [Start]; cancel the supplied context to shut down (or call [Stop]).
type Scheduler struct {
	Logger *slog.Logger
	mu     sync.Mutex
	tasks  []*Task
	stop   chan struct{}
	wg     sync.WaitGroup
	once   sync.Once
}

// New returns an empty Scheduler logging via the default slog logger.
func New() *Scheduler { return &Scheduler{Logger: slog.Default(), stop: make(chan struct{})} }

// WithLogger overrides the slog logger.
func (s *Scheduler) WithLogger(l *slog.Logger) *Scheduler { s.Logger = l; return s }

// Register adds a task — must be called before [Start].
func (s *Scheduler) Register(t *Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks = append(s.tasks, t)
}

// Cron is a convenience for `Register(&Task{..., Trigger: CronTrigger})`.
func (s *Scheduler) Cron(name, expr string, run func(ctx context.Context) error) error {
	c, err := ParseCron(expr)
	if err != nil {
		return err
	}
	s.Register(&Task{Name: name, Trigger: CronTrigger{Expr: c}, Run: run})
	return nil
}

// FixedRate registers a fixed-rate task starting now.
func (s *Scheduler) FixedRate(name string, period time.Duration, run func(ctx context.Context) error) {
	s.Register(&Task{Name: name, Trigger: FixedRateTrigger{Start: time.Now(), Period: period}, Run: run})
}

// FixedDelay registers a task that runs `delay` after each previous finish.
func (s *Scheduler) FixedDelay(name string, delay time.Duration, run func(ctx context.Context) error) {
	s.Register(&Task{Name: name, Trigger: &FixedDelayTrigger{Delay: delay}, Run: run})
}

// Start begins dispatching tasks. Blocks until ctx is cancelled or
// [Stop] is called.
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	tasks := append([]*Task(nil), s.tasks...)
	s.mu.Unlock()
	for _, t := range tasks {
		s.wg.Add(1)
		go s.runTask(ctx, t)
	}
	<-ctx.Done()
	close(s.stop)
	s.wg.Wait()
	return ctx.Err()
}

// Stop signals registered tasks to exit. Safe to call multiple times.
func (s *Scheduler) Stop() {
	s.once.Do(func() { close(s.stop) })
}

func (s *Scheduler) runTask(ctx context.Context, t *Task) {
	defer s.wg.Done()
	for {
		now := time.Now()
		next := t.Trigger.Next(now)
		if next.IsZero() {
			s.Logger.Warn("scheduler: task has no next trigger", "task", t.Name)
			return
		}
		wait := next.Sub(now)
		if wait < 0 {
			wait = 0
		}
		select {
		case <-ctx.Done():
			return
		case <-s.stop:
			return
		case <-time.After(wait):
		}
		s.invoke(ctx, t)
	}
}

func (s *Scheduler) invoke(ctx context.Context, t *Task) {
	defer func() {
		if r := recover(); r != nil {
			s.Logger.Error("scheduler: task panic", "task", t.Name, "panic", fmt.Sprintf("%v", r))
		}
	}()
	if fdt, ok := t.Trigger.(*FixedDelayTrigger); ok {
		err := t.Run(ctx)
		fdt.lastRun = time.Now()
		if err != nil && !errors.Is(err, context.Canceled) {
			s.Logger.Warn("scheduler: task error", "task", t.Name, "err", err)
		}
		return
	}
	if err := t.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		s.Logger.Warn("scheduler: task error", "task", t.Name, "err", err)
	}
}
