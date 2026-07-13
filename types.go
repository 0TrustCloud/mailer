package mailer

import "time"

// Template names for transactional mail.
const (
	TemplateInvite         = "invite"
	TemplateRegistration   = "registration"
	TemplateSignupApproved = "signup-approved"
	TemplateSignupRejected = "signup-rejected"
	TemplateVerifyEmail    = "verify-email"
)

// Message is a single outbound email.
type Message struct {
	ID        string            `json:"id,omitempty"`
	To        []string          `json:"to"`
	From      string            `json:"from,omitempty"`
	ReplyTo   string            `json:"reply_to,omitempty"`
	Subject   string            `json:"subject"`
	Text      string            `json:"text,omitempty"`
	HTML      string            `json:"html,omitempty"`
	Template  string            `json:"template,omitempty"`
	Vars      map[string]string `json:"vars,omitempty"`
	Tags      []string          `json:"tags,omitempty"`
	CreatedAt time.Time         `json:"created_at,omitempty"`
	Status    string            `json:"status,omitempty"`
}

// SendResponse is returned after enqueue.
type SendResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}