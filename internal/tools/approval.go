package tools

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log"
)

// The human-in-the-loop step shared by every state-changing tool.

type Decision string

const (
	Approved   Decision = "approved"
	Declined   Decision = "declined"
	Unanswered Decision = "unanswered"
)

// Approver shows the user a question and waits for their decision.
type Approver func(ctx context.Context, question string) (Decision, error)

// approval describes one thing the user is being asked to approve.
type approval struct {
	message     string
	fingerprint string
	refusal     string
	subject     string
}

// needsApproval is how a handler stops to ask: Set.Call puts the question to
// the user and, if they approve, runs the handler again.
type needsApproval struct{ approval }

func (n *needsApproval) Error() string { return n.refusal + ": it needs the user's approval" }

type approvedKey struct{}

func withApproved(ctx context.Context, fingerprint string) context.Context {
	return context.WithValue(ctx, approvedKey{}, fingerprint)
}

// requireApproval is nil only once the user has approved this exact operation.
// The handler must return any other result as it is, having changed nothing.
func requireApproval(ctx context.Context, a approval) error {
	approved, ok := ctx.Value(approvedKey{}).(string)
	if !ok {
		return &needsApproval{a}
	}
	if approved != a.fingerprint {
		return fmt.Errorf("%s: it changed while the approval was open, so what the user "+
			"approved is no longer what would be done", a.refusal)
	}
	log.Printf("%s: approved by the user", a.subject)
	return nil
}

// approve is nil for an explicit yes and nothing else.
func (s *Set) approve(ctx context.Context, a approval) error {
	if s.ask == nil {
		return fmt.Errorf("%s: there is no way to ask the user", a.refusal)
	}
	decision, err := s.ask(ctx, a.message)
	if err != nil {
		return fmt.Errorf("%s: asking the user: %w", a.refusal, err)
	}
	switch decision {
	case Approved:
		return nil
	case Declined:
		return fmt.Errorf("%s: the user declined it", a.refusal)
	default:
		return fmt.Errorf("%s: the user did not answer", a.refusal)
	}
}

// fingerprint identifies one operation, before the question and after it. The
// first part is the tool name; the rest are whatever decides what the
// operation does. Lengths go in too, so ("ab","c") and ("a","bc") differ.
func fingerprint(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		binary.Write(h, binary.BigEndian, uint32(len(p)))
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}
