package services

import "log"

type EmailSender interface {
    Send(to, subject, body string) error
}

// MockEmailSender logs emails to stdout. Replace with real SMTP/Sender later.
type MockEmailSender struct{}

func (m *MockEmailSender) Send(to, subject, body string) error {
    log.Printf("[MOCK EMAIL] To=%s Subject=%s\n%s\n", to, subject, body)
    return nil
}
