// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"errors"
	"strings"
	"testing"

	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type revisionSpanSpy struct {
	trace.Span
	recorded    []error
	statusCalls int
	code        otelcodes.Code
	description string
}

func (s *revisionSpanSpy) RecordError(err error, _ ...trace.EventOption) {
	s.recorded = append(s.recorded, err)
}

func (s *revisionSpanSpy) SetStatus(code otelcodes.Code, description string) {
	s.statusCalls++
	s.code = code
	s.description = description
}

func TestRevisionRecordCheckoutErrorSuccessLeavesSpanUntouched(t *testing.T) {
	spy := &revisionSpanSpy{}
	recordCheckoutError(spy, nil)
	if len(spy.recorded) != 0 {
		t.Fatalf("expected no recorded errors, got %d", len(spy.recorded))
	}
	if spy.statusCalls != 0 {
		t.Fatalf("expected no status calls, got %d", spy.statusCalls)
	}
}

func TestRevisionRecordCheckoutErrorRecordsExceptionAndStatus(t *testing.T) {
	spy := &revisionSpanSpy{}
	failure := errors.New("card 4111111111111111 declined")
	recordCheckoutError(spy, failure)
	if len(spy.recorded) != 1 || spy.recorded[0] != failure {
		t.Fatalf("expected the original error to be recorded once, got %v", spy.recorded)
	}
	if spy.statusCalls != 1 {
		t.Fatalf("expected one status call, got %d", spy.statusCalls)
	}
	if spy.code != otelcodes.Error {
		t.Fatalf("expected Error status, got %v", spy.code)
	}
	if spy.description != checkoutErrorStatusDescription {
		t.Fatalf("unexpected description %q", spy.description)
	}
}

func TestRevisionRecordCheckoutErrorDescriptionIsSanitized(t *testing.T) {
	spy := &revisionSpanSpy{}
	recordCheckoutError(spy, errors.New("secret-token user@example.com"))
	if strings.Contains(spy.description, "secret") || strings.Contains(spy.description, "@") {
		t.Fatalf("description leaked error details: %q", spy.description)
	}
	if spy.description == "" {
		t.Fatal("expected a non-empty fixed description")
	}
}
