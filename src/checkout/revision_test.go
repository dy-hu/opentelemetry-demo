// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"testing"

	pb "github.com/open-telemetry/opentelemetry-demo/src/checkout/genproto/oteldemo"
)

func revisionUnitsItem(id string, qty int32) *pb.OrderItem {
	return &pb.OrderItem{Item: &pb.CartItem{ProductId: id, Quantity: qty}}
}

func TestRevisionTotalOrderUnitsSumsQuantities(t *testing.T) {
	items := []*pb.OrderItem{
		revisionUnitsItem("a", 2),
		revisionUnitsItem("b", 3),
		revisionUnitsItem("c", 1),
	}
	if got := totalOrderUnits(items); got != 6 {
		t.Fatalf("expected 6 units, got %d", got)
	}
}

func TestRevisionTotalOrderUnitsEmptyAndNil(t *testing.T) {
	if got := totalOrderUnits(nil); got != 0 {
		t.Fatalf("expected 0 for nil, got %d", got)
	}
	items := []*pb.OrderItem{nil, {}, revisionUnitsItem("a", 4)}
	if got := totalOrderUnits(items); got != 4 {
		t.Fatalf("expected 4 ignoring nil entries, got %d", got)
	}
}

func TestRevisionTotalOrderUnitsIgnoresNonPositive(t *testing.T) {
	items := []*pb.OrderItem{revisionUnitsItem("a", -5), revisionUnitsItem("b", 0), revisionUnitsItem("c", 2)}
	if got := totalOrderUnits(items); got != 2 {
		t.Fatalf("expected 2, got %d", got)
	}
}

func TestRevisionTotalOrderUnitsNoInt32Overflow(t *testing.T) {
	max := int32(2147483647)
	items := []*pb.OrderItem{revisionUnitsItem("a", max), revisionUnitsItem("b", max)}
	if got := totalOrderUnits(items); got != int64(max)*2 {
		t.Fatalf("unexpected total %d", got)
	}
}

func TestRevisionOrderPlacedMessageIncludesDistinctAndUnits(t *testing.T) {
	items := []*pb.OrderItem{revisionUnitsItem("a", 2), revisionUnitsItem("b", 3)}
	got := orderPlacedMessage("order-1", items, 12.5, "USD", 42)
	want := "Order placed: order-1, 2 distinct items, 5 total units, total 12.50 USD in 42 ms"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
