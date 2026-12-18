package security

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Mail is an outbound message.
type Mail struct {
	To      string    `json:"to"`
	Subject string    `json:"subject"`
	Body    string    `json:"body"`
	SentAt  time.Time `json:"sentAt"`
}

// Mailer delivers transactional email.
type Mailer interface {
	Send(m Mail) error
}

// OutboxMailer is the local dev stand-in: it logs mail and appends it to a
// JSONL outbox file instead of contacting an SMTP server.
type OutboxMailer struct {
	path string
	mu   sync.Mutex
	Sent []Mail
}

func NewOutboxMailer(path string) *OutboxMailer { return &OutboxMailer{path: path} }

func (m *OutboxMailer) Send(mail Mail) error {
	mail.SentAt = time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Sent = append(m.Sent, mail)
	log.Printf("[dev-mail] to=%s subject=%q\n%s", mail.To, mail.Subject, mail.Body)
	if m.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(m.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(mail)
}

// Last returns the most recent message sent to an address (tests/dev tools).
func (m *OutboxMailer) Last(to string) (Mail, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.Sent) - 1; i >= 0; i-- {
		if m.Sent[i].To == to {
			return m.Sent[i], true
		}
	}
	return Mail{}, false
}
