// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"math"
	"testing"

	pb "github.com/open-telemetry/opentelemetry-demo/src/checkout/genproto/oteldemo"
)

func revisionAssertClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

func TestRevisionMoneyToTelemetryFloat(t *testing.T) {
	cases := []struct {
		name  string
		input *pb.Money
		want  float64
	}{
		{"nil money", nil, 0},
		{"whole units", &pb.Money{CurrencyCode: "USD", Units: 5}, 5},
		{"cents", &pb.Money{CurrencyCode: "USD", Units: 12, Nanos: 340000000}, 12.34},
		{"sub-cent preserved", &pb.Money{CurrencyCode: "USD", Units: 3, Nanos: 4567890}, 3.00456789},
		{"only sub-cent", &pb.Money{CurrencyCode: "EUR", Nanos: 4000000}, 0.004},
		{"negative units and nanos", &pb.Money{CurrencyCode: "USD", Units: -2, Nanos: -250000000}, -2.25},
		{"negative nanos only", &pb.Money{CurrencyCode: "USD", Nanos: -500000000}, -0.5},
		{"tiny negative nanos", &pb.Money{CurrencyCode: "USD", Nanos: -5}, -5e-9},
	}
	for _, tc := range cases {
		revisionAssertClose(t, tc.name, moneyToTelemetryFloat(tc.input), tc.want)
	}
}

func TestRevisionMoneyToTelemetryFloatKeepsSubCentDifference(t *testing.T) {
	a := moneyToTelemetryFloat(&pb.Money{Units: 1, Nanos: 10000000})
	b := moneyToTelemetryFloat(&pb.Money{Units: 1, Nanos: 19999999})
	if !(b > a) {
		t.Fatalf("expected sub-cent difference to be kept, got %v and %v", a, b)
	}
	revisionAssertClose(t, "difference", b-a, 0.009999999)
}
