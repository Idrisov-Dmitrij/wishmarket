package rabbitmq

import (
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestAwaitConfirm(t *testing.T) {
	for _, test := range []struct {
		name     string
		ack      bool
		returned bool
		success  bool
	}{
		{"confirmed", true, false, true},
		{"nack", false, false, false},
		{"unroutable but acknowledged", true, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			confirms := make(chan amqp.Confirmation, 1)
			returns := make(chan amqp.Return, 1)
			if test.returned {
				returns <- amqp.Return{}
			}
			confirms <- amqp.Confirmation{Ack: test.ack}
			if err := awaitConfirm(t.Context(), confirms, returns); (err == nil) != test.success {
				t.Fatalf("unexpected confirm: %v", err)
			}
		})
	}
}
