// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func revisionShippingCheckout(status int, body string, seenPath *string) *checkout {
	return &checkout{
		shippingSvcAddr: "http://shipping.test",
		httpClient: &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			*seenPath = r.URL.Path
			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		})},
	}
}

func TestRevisionQuoteShippingNon200Error(t *testing.T) {
	var path string
	cs := revisionShippingCheckout(http.StatusServiceUnavailable, "secret-quote-body", &path)
	_, err := cs.quoteShipping(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if path != "/get-quote" {
		t.Fatalf("unexpected path %q", path)
	}
	msg := err.Error()
	if !strings.Contains(msg, "shipping quote") || !strings.Contains(msg, "/get-quote") || !strings.Contains(msg, "503") {
		t.Fatalf("error missing quote endpoint or status: %q", msg)
	}
	if strings.Contains(msg, "secret-quote-body") || strings.Contains(msg, "/ship-order") {
		t.Fatalf("error has unexpected content: %q", msg)
	}
}

func TestRevisionShipOrderNon200Error(t *testing.T) {
	var path string
	cs := revisionShippingCheckout(http.StatusBadGateway, "secret-ship-body", &path)
	_, err := cs.shipOrder(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if path != "/ship-order" {
		t.Fatalf("unexpected path %q", path)
	}
	msg := err.Error()
	if !strings.Contains(msg, "ship order") || !strings.Contains(msg, "/ship-order") || !strings.Contains(msg, "502") {
		t.Fatalf("error missing shipment endpoint or status: %q", msg)
	}
	if strings.Contains(msg, "secret-ship-body") || strings.Contains(msg, "/get-quote") {
		t.Fatalf("error has unexpected content: %q", msg)
	}
}

func TestRevisionShipOrderSuccessStillWorks(t *testing.T) {
	var path string
	cs := revisionShippingCheckout(http.StatusOK, `{"tracking_id":"trk-1"}`, &path)
	id, err := cs.shipOrder(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "trk-1" {
		t.Fatalf("unexpected tracking id %q", id)
	}
}

func TestRevisionQuoteShippingSuccessStillWorks(t *testing.T) {
	var path string
	cs := revisionShippingCheckout(http.StatusOK, `{"cost_usd":{"currency_code":"USD","units":5,"nanos":0}}`, &path)
	cost, err := cs.quoteShipping(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cost.GetUnits() != 5 || cost.GetCurrencyCode() != "USD" {
		t.Fatalf("unexpected cost %v", cost)
	}
}
