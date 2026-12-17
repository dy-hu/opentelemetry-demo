// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"testing"

	pb "github.com/open-telemetry/opentelemetry-demo/src/checkout/genproto/oteldemo"
)

func revisionTotalMoney(cur string, units int64, nanos int32) *pb.Money {
	return &pb.Money{CurrencyCode: cur, Units: units, Nanos: nanos}
}

func revisionTotalItem(id string, qty int32, cost *pb.Money) *pb.OrderItem {
	return &pb.OrderItem{Item: &pb.CartItem{ProductId: id, Quantity: qty}, Cost: cost}
}

func TestRevisionCalculateOrderTotalMultiLineQuantities(t *testing.T) {
	shipping := revisionTotalMoney("USD", 5, 500000000)
	items := []*pb.OrderItem{
		revisionTotalItem("A", 2, revisionTotalMoney("USD", 10, 250000000)),
		revisionTotalItem("B", 3, revisionTotalMoney("USD", 1, 100000000)),
	}
	total, err := calculateOrderTotal("USD", shipping, items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total.GetCurrencyCode() != "USD" || total.GetUnits() != 29 || total.GetNanos() != 300000000 {
		t.Fatalf("unexpected total: %v", total)
	}
	if shipping.GetUnits() != 5 || shipping.GetNanos() != 500000000 {
		t.Fatalf("shipping was mutated: %v", shipping)
	}
}

func TestRevisionCalculateOrderTotalShippingAppliedOnce(t *testing.T) {
	shipping := revisionTotalMoney("EUR", 4, 0)
	items := []*pb.OrderItem{
		revisionTotalItem("A", 1, revisionTotalMoney("EUR", 3, 0)),
		revisionTotalItem("B", 1, revisionTotalMoney("EUR", 2, 0)),
		revisionTotalItem("C", 1, revisionTotalMoney("EUR", 1, 0)),
	}
	total, err := calculateOrderTotal("EUR", shipping, items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total.GetUnits() != 10 || total.GetNanos() != 0 {
		t.Fatalf("expected 10 (6 items + 4 shipping once), got %v", total)
	}
}

func TestRevisionCalculateOrderTotalNoItemsReturnsShipping(t *testing.T) {
	total, err := calculateOrderTotal("USD", revisionTotalMoney("USD", 7, 990000000), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total.GetUnits() != 7 || total.GetNanos() != 990000000 {
		t.Fatalf("unexpected total: %v", total)
	}
}

func TestRevisionCalculateOrderTotalMismatchedCurrency(t *testing.T) {
	items := []*pb.OrderItem{
		revisionTotalItem("A", 1, revisionTotalMoney("EUR", 3, 0)),
	}
	if _, err := calculateOrderTotal("USD", revisionTotalMoney("USD", 1, 0), items); err == nil {
		t.Fatal("expected error for mismatched item currency")
	}
	if _, err := calculateOrderTotal("USD", revisionTotalMoney("EUR", 1, 0), nil); err == nil {
		t.Fatal("expected error for mismatched shipping currency")
	}
}

func TestRevisionCalculateOrderTotalMissingCost(t *testing.T) {
	items := []*pb.OrderItem{revisionTotalItem("A", 2, nil)}
	if _, err := calculateOrderTotal("USD", revisionTotalMoney("USD", 1, 0), items); err == nil {
		t.Fatal("expected error for item without cost")
	}
}
