// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	pb "github.com/open-telemetry/opentelemetry-demo/src/checkout/genproto/oteldemo"
)

func revisionQuoteCheckout(rt roundTripperFunc) *checkout {
	return &checkout{
		shippingSvcAddr: "http://shipping.invalid",
		httpClient:      &http.Client{Transport: rt},
	}
}

func revisionQuoteOK() *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"cost_usd":{"currency_code":"USD","units":8,"nanos":500000000}}`)),
	}
}

func TestRevisionQuoteShippingAppliesThreeSecondDeadline(t *testing.T) {
	var deadline time.Time
	var hasDeadline bool
	var method, path string
	cs := revisionQuoteCheckout(func(r *http.Request) (*http.Response, error) {
		deadline, hasDeadline = r.Context().Deadline()
		method, path = r.Method, r.URL.Path
		return revisionQuoteOK(), nil
	})

	before := time.Now()
	quote, err := cs.quoteShipping(context.Background(), &pb.Address{}, nil)
	after := time.Now()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.GetUnits() != 8 || quote.GetNanos() != 500000000 {
		t.Fatalf("unexpected quote: %v", quote)
	}
	if method != "POST" || path != "/get-quote" {
		t.Fatalf("unexpected request %s %s", method, path)
	}
	if !hasDeadline {
		t.Fatal("expected request context to carry a deadline")
	}
	if deadline.Before(before.Add(shippingQuoteTimeout)) || deadline.After(after.Add(shippingQuoteTimeout)) {
		t.Fatalf("deadline %v outside expected window [%v, %v]", deadline, before.Add(shippingQuoteTimeout), after.Add(shippingQuoteTimeout))
	}
}

func TestRevisionQuoteShippingKeepsEarlierCallerDeadline(t *testing.T) {
	parent, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	parentDeadline, _ := parent.Deadline()

	var got time.Time
	cs := revisionQuoteCheckout(func(r *http.Request) (*http.Response, error) {
		got, _ = r.Context().Deadline()
		return revisionQuoteOK(), nil
	})
	if _, err := cs.quoteShipping(parent, &pb.Address{}, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Equal(parentDeadline) {
		t.Fatalf("expected caller deadline %v, got %v", parentDeadline, got)
	}
}

func TestRevisionQuoteShippingFailsWhenTransportBlocksPastDeadline(t *testing.T) {
	parent, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	cs := revisionQuoteCheckout(func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	start := time.Now()
	quote, err := cs.quoteShipping(parent, &pb.Address{}, nil)
	if err == nil || quote != nil {
		t.Fatalf("expected error and nil quote, got %v, %v", quote, err)
	}
	if !strings.Contains(err.Error(), "failed POST to shipping service") {
		t.Fatalf("unexpected error text: %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("call did not stop promptly: %v", time.Since(start))
	}
}
