// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"google.golang.org/grpc"

	pb "github.com/open-telemetry/opentelemetry-demo/src/checkout/genproto/oteldemo"
)

type revisionCartStub struct {
	pb.CartServiceClient
	err   error
	calls int
	user  string
}

func (s *revisionCartStub) EmptyCart(ctx context.Context, in *pb.EmptyCartRequest, opts ...grpc.CallOption) (*pb.Empty, error) {
	s.calls++
	s.user = in.GetUserId()
	if s.err != nil {
		return nil, s.err
	}
	return &pb.Empty{}, nil
}

func revisionCaptureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	old := logger
	logger = slog.New(slog.NewJSONHandler(buf, nil))
	t.Cleanup(func() { logger = old })
	return buf
}

func TestRevisionClearCartAfterOrderSuccessIsSilent(t *testing.T) {
	buf := revisionCaptureLogs(t)
	stub := &revisionCartStub{}
	cs := &checkout{cartSvcClient: stub}

	cs.clearCartAfterOrder(context.Background(), "user-1", "order-1")

	if stub.calls != 1 {
		t.Fatalf("expected 1 EmptyCart call, got %d", stub.calls)
	}
	if stub.user != "user-1" {
		t.Fatalf("unexpected user id %q", stub.user)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected no log output, got %s", buf.String())
	}
}

func TestRevisionClearCartAfterOrderFailureIsReportedOnce(t *testing.T) {
	buf := revisionCaptureLogs(t)
	stub := &revisionCartStub{err: errors.New("cart unavailable")}
	cs := &checkout{cartSvcClient: stub}

	cs.clearCartAfterOrder(context.Background(), "user-2", "order-2")

	if stub.calls != 1 {
		t.Fatalf("cleanup must not be retried, got %d calls", stub.calls)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected exactly one log line, got %d: %s", len(lines), buf.String())
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatalf("invalid log json: %v", err)
	}
	if rec["level"] != "WARN" {
		t.Errorf("expected WARN level, got %v", rec["level"])
	}
	if rec["demo.order.id"] != "order-2" {
		t.Errorf("missing order id, got %v", rec["demo.order.id"])
	}
	if rec["user.id"] != "user-2" {
		t.Errorf("missing user id, got %v", rec["user.id"])
	}
	errText, _ := rec["error"].(string)
	if !strings.Contains(errText, "cart unavailable") {
		t.Errorf("underlying error missing from log: %q", errText)
	}
}
