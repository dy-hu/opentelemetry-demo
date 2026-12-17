// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"google.golang.org/grpc"

	pb "github.com/open-telemetry/opentelemetry-demo/src/checkout/genproto/oteldemo"
)

type revisionChargeStub struct {
	pb.PaymentServiceClient
	resp *pb.ChargeResponse
	err  error
	seen *pb.ChargeRequest
}

func (s *revisionChargeStub) Charge(ctx context.Context, in *pb.ChargeRequest, opts ...grpc.CallOption) (*pb.ChargeResponse, error) {
	s.seen = in
	return s.resp, s.err
}

func TestRevisionChargeCardRejectsBlankTransactionID(t *testing.T) {
	cases := map[string]*pb.ChargeResponse{
		"nil response": nil,
		"empty":        {TransactionId: ""},
		"spaces":       {TransactionId: "   "},
		"whitespace":   {TransactionId: "\t\n "},
	}
	for name, resp := range cases {
		t.Run(name, func(t *testing.T) {
			stub := &revisionChargeStub{resp: resp}
			cs := &checkout{paymentSvcClient: stub}
			id, err := cs.chargeCard(context.Background(), &pb.Money{CurrencyCode: "USD", Units: 5}, &pb.CreditCardInfo{})
			if err == nil {
				t.Fatalf("expected error, got id %q", id)
			}
			if id != "" {
				t.Fatalf("expected empty id, got %q", id)
			}
			if !strings.Contains(err.Error(), "transaction ID") {
				t.Fatalf("unexpected error message: %v", err)
			}
		})
	}
}

func TestRevisionChargeCardKeepsValidTransactionID(t *testing.T) {
	stub := &revisionChargeStub{resp: &pb.ChargeResponse{TransactionId: "tx-123"}}
	cs := &checkout{paymentSvcClient: stub}
	amount := &pb.Money{CurrencyCode: "USD", Units: 12}
	id, err := cs.chargeCard(context.Background(), amount, &pb.CreditCardInfo{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "tx-123" {
		t.Fatalf("expected tx-123, got %q", id)
	}
	if stub.seen == nil || stub.seen.GetAmount().GetUnits() != 12 {
		t.Fatalf("charge request was not forwarded with the amount")
	}
}

func TestRevisionChargeCardPropagatesRPCError(t *testing.T) {
	boom := errors.New("payment down")
	stub := &revisionChargeStub{resp: &pb.ChargeResponse{TransactionId: "ignored"}, err: boom}
	cs := &checkout{paymentSvcClient: stub}
	id, err := cs.chargeCard(context.Background(), &pb.Money{}, &pb.CreditCardInfo{})
	if !errors.Is(err, boom) {
		t.Fatalf("expected wrapped rpc error, got %v", err)
	}
	if id != "" {
		t.Fatalf("expected empty id, got %q", id)
	}
}
