// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestRevisionEmailFailureCategory(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"status", errors.New("failed POST to email service: expected 200, got 500"), "unexpected_status"},
		{"timeout", fmt.Errorf("failed POST to email service: context deadline exceeded"), "timeout"},
		{"request", errors.New("failed POST to email service: dial refused"), "request_failed"},
		{"create", errors.New("failed to create request: bad url"), "request_creation_failed"},
		{"marshal", errors.New("failed to marshal order to JSON: x"), "marshal_failed"},
		{"other", errors.New("something else"), "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := emailFailureCategory(tc.err); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRevisionEmailFailureCategoryOmitsSensitiveText(t *testing.T) {
	secret := "synthetic.person@example.invalid"
	err := fmt.Errorf("failed POST to email service: rejected recipient %s", secret)
	got := emailFailureCategory(err)
	if got != "request_failed" {
		t.Fatalf("unexpected category %q", got)
	}
	if strings.Contains(got, secret) || strings.Contains(got, "@") {
		t.Fatalf("category leaked sensitive text: %q", got)
	}
}
