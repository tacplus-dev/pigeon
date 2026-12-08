// Copyright (c) 2026 Jody Scott
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/tacplus-dev/pigeon/internal/host"
	coop_pb "github.com/tacplus-dev/pigeon/tacplus/types/services/coop"
)

func TestStartupReadyRetriesWithoutTask(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		h := &host.Host{Publish: func(context.Context, *coop_pb.PigeonMessage) error {
			calls++
			if calls == 1 {
				return errors.New("temporary broker failure")
			}
			return nil
		}}
		retryReady(t.Context(), h)
		if calls != 2 {
			t.Fatalf("got %d startup Ready publish calls, want 2", calls)
		}
	})
}

func TestStartupReadyStopsWhenRunEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		calls := 0
		h := &host.Host{Publish: func(context.Context, *coop_pb.PigeonMessage) error {
			calls++
			return errors.New("temporary broker failure")
		}}
		done := make(chan struct{})
		go func() {
			retryReady(ctx, h)
			close(done)
		}()
		synctest.Wait()
		cancel()
		<-done
		if calls != 1 {
			t.Fatalf("got %d startup Ready publish calls, want 1", calls)
		}
	})
}
