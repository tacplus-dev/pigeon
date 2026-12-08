// Copyright (c) 2026 Jody Scott
// SPDX-License-Identifier: Apache-2.0

package host

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	coop_pb "github.com/tacplus-dev/pigeon/tacplus/types/services/coop"
	pigeon_pb "github.com/tacplus-dev/pigeon/tacplus/types/shared/pigeon"
)

const (
	dog  = "spiffe://local.dev/tenants/acme/services/tenantecho"
	self = "spiffe://local.dev/system/services/coop/workloads/pigeon-01run"
)

func newHost() (*Host, *[]*coop_pb.PigeonMessage) {
	var sent []*coop_pb.PigeonMessage
	h := &Host{
		Run:     Run{RunID: "01run", ThreadID: "01run", Tenant: "/tenants/acme", Kind: "echo.ping", Caller: dog},
		Self:    self,
		Publish: func(_ context.Context, m *coop_pb.PigeonMessage) error { sent = append(sent, m); return nil },
		Kinds:   BuiltinKinds,
		Now:     func() time.Time { return time.Unix(1_700_000_000, 0) },
	}
	return h, &sent
}

func task(t *testing.T, sender, kind string, req []byte) *coop_pb.PigeonMessage {
	t.Helper()
	body, err := proto.Marshal(&pigeon_pb.ToPigeon{Body: &pigeon_pb.ToPigeon_Task{Task: &pigeon_pb.PigeonTask{Kind: kind, JobId: "j", Request: req}}})
	if err != nil {
		t.Fatal(err)
	}
	return &coop_pb.PigeonMessage{RunId: "01run", ThreadId: "01run", Direction: coop_pb.Direction_DIRECTION_TO_PIGEON, Kind: "echo.ping", Seq: 1, Body: body, TenantNamespace: "/tenants/acme", SpiffeId: sender}
}

func from(t *testing.T, m *coop_pb.PigeonMessage) *pigeon_pb.FromPigeon {
	t.Helper()
	var f pigeon_pb.FromPigeon
	if err := proto.Unmarshal(m.GetBody(), &f); err != nil {
		t.Fatal(err)
	}
	return &f
}

func TestEchoRoundTrip(t *testing.T) {
	ctx := context.Background()
	h, sent := newHost()
	if err := h.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	if len(*sent) != 1 || from(t, (*sent)[0]).GetReady() == nil {
		t.Fatalf("Ready is said once: %v", *sent)
	}
	if err := h.OnMessage(ctx, task(t, dog, "echo.ping", []byte("hello")), nil); err != nil {
		t.Fatal(err)
	}
	if len(*sent) != 2 {
		t.Fatalf("want one result, got %d messages", len(*sent))
	}
	m := (*sent)[1]
	r := from(t, m).GetResult()
	if string(r.GetResult()) != "hello" || r.GetStatus() != pigeon_pb.ResultStatus_RESULT_STATUS_OK || r.GetModeUsed() != pigeon_pb.RunMode_RUN_MODE_SCRIPT {
		t.Fatalf("result %v", r)
	}
	if m.GetDirection() != coop_pb.Direction_DIRECTION_FROM_PIGEON || m.GetSpiffeId() != "" || m.GetSeq() != 2 || m.GetTenantNamespace() != "/tenants/acme" || m.GetRunId() != "01run" {
		t.Fatalf("envelope %v", m)
	}
}

func TestReadyPrecedesTheFirstResult(t *testing.T) {
	ctx := context.Background()
	h, sent := newHost()
	if err := h.OnMessage(ctx, task(t, dog, "echo.ping", []byte("x")), nil); err != nil {
		t.Fatal(err)
	}
	if len(*sent) != 2 || from(t, (*sent)[0]).GetReady() == nil || from(t, (*sent)[1]).GetResult() == nil {
		t.Fatalf("want Ready then Result: %v", *sent)
	}
}

func TestIgnoresWhatIsNotItsDogsTask(t *testing.T) {
	ctx := context.Background()
	h, sent := newHost()
	other := task(t, dog, "echo.ping", []byte("x"))
	other.RunId = "99other"
	_ = h.OnMessage(ctx, other, nil)
	_ = h.OnMessage(ctx, task(t, "spiffe://local.dev/tenants/acme/services/other", "echo.ping", []byte("x")), nil)
	mine := task(t, dog, "echo.ping", []byte("x"))
	mine.Direction = coop_pb.Direction_DIRECTION_FROM_PIGEON
	_ = h.OnMessage(ctx, mine, nil)
	if len(*sent) != 0 {
		t.Fatalf("answered something not its own: %v", *sent)
	}
	// A task for another kind fails INVALID_TASK (after Ready).
	if err := h.OnMessage(ctx, task(t, dog, "texas811.file", nil), nil); err != nil {
		t.Fatal(err)
	}
	r := from(t, (*sent)[len(*sent)-1]).GetResult()
	if r.GetStatus() != pigeon_pb.ResultStatus_RESULT_STATUS_FAILED || r.GetFailure().GetCode() != pigeon_pb.FailureCode_FAILURE_CODE_INVALID_TASK {
		t.Fatalf("wrong kind: %v", r)
	}
}

func TestEndedByTheCoopClosesDone(t *testing.T) {
	ctx := context.Background()
	h, _ := newHost()
	done := h.Done()
	select {
	case <-done:
		t.Fatal("done before the coop said anything")
	default:
	}
	_ = h.OnMessage(ctx, &coop_pb.PigeonMessage{RunId: "01run", Direction: coop_pb.Direction_DIRECTION_FROM_COOP,
		Error: &coop_pb.MessageError{Detail: "ended: done"}}, nil)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("the coop's end message did not close Done")
	}
}

// Every message a task causes carries the task's trace_id: the Ready it
// triggers, its result and each failure.
func TestTraceIDArrivesOnWhatTheTaskCauses(t *testing.T) {
	ctx := context.Background()
	traced := func(m *coop_pb.PigeonMessage) *coop_pb.PigeonMessage { m.TraceId = "t1"; return m }
	check := func(t *testing.T, sent []*coop_pb.PigeonMessage, want int) {
		t.Helper()
		if len(sent) != want {
			t.Fatalf("want %d messages, got %d: %v", want, len(sent), sent)
		}
		for i, m := range sent {
			if m.GetTraceId() != "t1" {
				t.Fatalf("message %d dropped the inbound trace_id: %q", i, m.GetTraceId())
			}
		}
	}
	failed := func(t *testing.T, m *coop_pb.PigeonMessage, code pigeon_pb.FailureCode) {
		t.Helper()
		r := from(t, m).GetResult()
		if r.GetStatus() != pigeon_pb.ResultStatus_RESULT_STATUS_FAILED || r.GetFailure().GetCode() != code {
			t.Fatalf("want failure %v: %v", code, r)
		}
	}

	t.Run("result and the Ready it triggers", func(t *testing.T) {
		h, sent := newHost()
		if err := h.OnMessage(ctx, traced(task(t, dog, "echo.ping", []byte("x"))), nil); err != nil {
			t.Fatal(err)
		}
		check(t, *sent, 2)
		if from(t, (*sent)[0]).GetReady() == nil || from(t, (*sent)[1]).GetResult().GetStatus() != pigeon_pb.ResultStatus_RESULT_STATUS_OK {
			t.Fatalf("want Ready then an OK Result: %v", *sent)
		}
	})
	t.Run("bad body", func(t *testing.T) {
		h, sent := newHost()
		m := traced(task(t, dog, "echo.ping", nil))
		m.Body = []byte{0xff}
		if err := h.OnMessage(ctx, m, nil); err != nil {
			t.Fatal(err)
		}
		check(t, *sent, 1)
		failed(t, (*sent)[0], pigeon_pb.FailureCode_FAILURE_CODE_INVALID_TASK)
	})
	t.Run("wrong kind", func(t *testing.T) {
		h, sent := newHost()
		if err := h.OnMessage(ctx, traced(task(t, dog, "texas811.file", nil)), nil); err != nil {
			t.Fatal(err)
		}
		check(t, *sent, 2)
		failed(t, (*sent)[1], pigeon_pb.FailureCode_FAILURE_CODE_INVALID_TASK)
	})
	t.Run("kind error", func(t *testing.T) {
		h, sent := newHost()
		h.Kinds = map[string]Kind{"echo.ping": func(context.Context, *pigeon_pb.PigeonTask) (*pigeon_pb.PigeonResult, error) {
			return nil, errors.New("boom")
		}}
		if err := h.OnMessage(ctx, traced(task(t, dog, "echo.ping", nil)), nil); err != nil {
			t.Fatal(err)
		}
		check(t, *sent, 2)
		failed(t, (*sent)[1], pigeon_pb.FailureCode_FAILURE_CODE_SCRIPT_FAILED)
	})
	t.Run("startup Ready has none", func(t *testing.T) {
		h, sent := newHost()
		if err := h.Ready(ctx); err != nil {
			t.Fatal(err)
		}
		if err := h.OnMessage(ctx, traced(task(t, dog, "echo.ping", []byte("x"))), nil); err != nil {
			t.Fatal(err)
		}
		if len(*sent) != 2 || (*sent)[0].GetTraceId() != "" || (*sent)[1].GetTraceId() != "t1" {
			t.Fatalf("want an untraced startup Ready, then a result with t1: %v", *sent)
		}
	})
}

// A Ready whose publish fails leaves the host not ready, so Ready can be said
// again (tacplus-dev/pigeon#26).
func TestReadyRetriesAfterPublishFailure(t *testing.T) {
	ctx := context.Background()
	h, sent := newHost()
	calls := 0
	h.Publish = func(_ context.Context, m *coop_pb.PigeonMessage) error {
		calls++
		if calls == 1 {
			return errors.New("temporary broker failure")
		}
		*sent = append(*sent, m)
		return nil
	}
	if err := h.Ready(ctx); err == nil {
		t.Fatal("the first publish fails, so Ready must too")
	}
	if err := h.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("Ready was not retried after its publish failed: got %d publish calls, want 2", calls)
	}
	if err := h.Ready(ctx); err != nil || calls != 2 {
		t.Fatalf("Ready is said once it has been published: err %v, %d publish calls", err, calls)
	}
}

// blockedReady is a host whose Ready publish blocks until release is closed;
// started is closed when it is in the publisher. published records each
// publish that returned nil, in order: "ready" or "result".
func blockedReady(t *testing.T) (h *Host, started, release chan struct{}, published func() []string) {
	t.Helper()
	h, _ = newHost()
	started, release = make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	var out []string
	var once sync.Once
	h.Publish = func(_ context.Context, m *coop_pb.PigeonMessage) error {
		f := from(t, m)
		if f.GetReady() != nil {
			once.Do(func() { close(started) })
			<-release
		}
		mu.Lock()
		defer mu.Unlock()
		if f.GetReady() != nil {
			out = append(out, "ready")
		} else {
			out = append(out, "result")
		}
		return nil
	}
	return h, started, release, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), out...)
	}
}

// A task that arrives while the startup Ready is still in the publisher waits
// for it: the coop drops a result for a run its Ready has not made RUNNING
// (tacplus-dev/pigeon#26).
func TestConcurrentTaskWaitsForReadyPublication(t *testing.T) {
	ctx := context.Background()
	h, started, release, published := blockedReady(t)
	readyDone := make(chan error, 1)
	go func() { readyDone <- h.Ready(ctx) }()
	<-started
	taskDone := make(chan error, 1)
	go func() { taskDone <- h.OnMessage(ctx, task(t, dog, "echo.ping", []byte("x")), nil) }()
	select {
	case err := <-taskDone: // the task did not wait; the order check below says so
		taskDone <- err
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	for name, ch := range map[string]chan error{"Ready": readyDone, "task": taskDone} {
		select {
		case err := <-ch:
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s did not return", name)
		}
	}
	if got := published(); len(got) != 2 || got[0] != "ready" || got[1] != "result" {
		t.Fatalf("want Ready published before Result, got %v", got)
	}
}

// A task whose context ends while Ready is still unpublished returns the
// context's error and publishes nothing (tacplus-dev/pigeon#26).
func TestTaskContextEndsBeforeReadyIsPublished(t *testing.T) {
	h, started, release, published := blockedReady(t)
	readyDone := make(chan error, 1)
	go func() { readyDone <- h.Ready(context.Background()) }()
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	taskDone := make(chan error, 1)
	go func() { taskDone <- h.OnMessage(ctx, task(t, dog, "echo.ping", []byte("x")), nil) }()
	var err error
	select {
	case err = <-taskDone:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("the task did not return when its context ended")
	}
	if got := published(); len(got) != 0 {
		t.Fatalf("published %v before Ready was", got)
	}
	close(release)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want the context's error, got %v", err)
	}
	if err := <-readyDone; err != nil {
		t.Fatal(err)
	}
	if got := published(); len(got) != 1 || got[0] != "ready" {
		t.Fatalf("want only Ready, got %v", got)
	}
}

// A task waiting on a Ready whose publish fails says Ready itself, then its
// result.
func TestTaskSaysReadyWhenTheStartupReadyFails(t *testing.T) {
	ctx := context.Background()
	h, sent := newHost()
	started, release := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	calls := 0
	h.Publish = func(_ context.Context, m *coop_pb.PigeonMessage) error {
		mu.Lock()
		calls++
		first := calls == 1
		mu.Unlock()
		if first {
			close(started)
			<-release
			return errors.New("temporary broker failure")
		}
		mu.Lock()
		defer mu.Unlock()
		*sent = append(*sent, m)
		return nil
	}
	readyDone := make(chan error, 1)
	go func() { readyDone <- h.Ready(ctx) }()
	<-started
	taskDone := make(chan error, 1)
	go func() { taskDone <- h.OnMessage(ctx, task(t, dog, "echo.ping", []byte("x")), nil) }()
	time.Sleep(50 * time.Millisecond)
	close(release)
	if err := <-readyDone; err == nil {
		t.Fatal("the startup Ready's publish failed, so Ready must too")
	}
	select {
	case err := <-taskDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the task did not return")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(*sent) != 2 || from(t, (*sent)[0]).GetReady() == nil || from(t, (*sent)[1]).GetResult() == nil {
		t.Fatalf("want the task's Ready, then its Result: %v", *sent)
	}
}
