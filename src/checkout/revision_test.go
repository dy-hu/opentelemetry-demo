// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"testing"

	"github.com/IBM/sarama"
)

type revisionHandoffProducer struct {
	sarama.AsyncProducer
}

func TestRevisionHandoffDisabledWithoutAddress(t *testing.T) {
	if got := decideKafkaHandoff("", nil); got != kafkaHandoffDisabled {
		t.Fatalf("expected disabled, got %v", got)
	}
}

func TestRevisionHandoffDisabledIgnoresClient(t *testing.T) {
	if got := decideKafkaHandoff("", revisionHandoffProducer{}); got != kafkaHandoffDisabled {
		t.Fatalf("expected disabled, got %v", got)
	}
}

func TestRevisionHandoffMissingClient(t *testing.T) {
	got := decideKafkaHandoff("kafka:9092", nil)
	if got != kafkaHandoffMissingClient {
		t.Fatalf("expected missing client, got %v", got)
	}
	if got == kafkaHandoffDisabled || got == kafkaHandoffPublish {
		t.Fatal("missing client must be distinct from disabled and publish")
	}
}

func TestRevisionHandoffPublishWhenConfigured(t *testing.T) {
	if got := decideKafkaHandoff("kafka:9092", revisionHandoffProducer{}); got != kafkaHandoffPublish {
		t.Fatalf("expected publish, got %v", got)
	}
}
