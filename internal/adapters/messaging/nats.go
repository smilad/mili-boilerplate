package messaging

import (
	"fmt"

	"clean-arch/pkg/config"

	"github.com/nats-io/nats.go"
)

// NATSAdapter handles NATS messaging connections
type NATSAdapter struct {
	conn *nats.Conn
	js   nats.JetStreamContext
}

// NewNATSAdapter creates a new NATS adapter
func NewNATSAdapter(cfg *config.Config) (*NATSAdapter, error) {
	// Connect to NATS
	conn, err := nats.Connect(cfg.NATS.URL, nats.Name(cfg.NATS.ClientName))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	// Create JetStream context
	js, err := conn.JetStream()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	return &NATSAdapter{
		conn: conn,
		js:   js,
	}, nil
}

// GetConnection returns the NATS connection
func (n *NATSAdapter) GetConnection() *nats.Conn {
	return n.conn
}

// GetJetStream returns the JetStream context
func (n *NATSAdapter) GetJetStream() nats.JetStreamContext {
	return n.js
}

// Publish publishes a message to a subject
func (n *NATSAdapter) Publish(subject string, data []byte) error {
	return n.conn.Publish(subject, data)
}

// Subscribe subscribes to a subject
func (n *NATSAdapter) Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error) {
	return n.conn.Subscribe(subject, handler)
}

// Close closes the NATS connection
func (n *NATSAdapter) Close() {
	n.conn.Close()
}
