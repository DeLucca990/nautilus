// Package tools is what the bot can do on this server: each tool's name,
// description, arguments and handler.
package tools

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
)

type Tool struct {
	Name        string
	Description string

	// Everyone lets any allowed user call it. Left out, the tool is admin
	// only, so forgetting it never opens one up.
	Everyone bool

	// Schema is inferred by Add from the handler's input type.
	Schema *jsonschema.Schema

	call func(ctx context.Context, args json.RawMessage) (string, error)
}

// Set is the tools this install has: a service that is not configured has none.
type Set struct {
	tools []*Tool // sorted by name
	ask   Approver
}

// New registers every tool the environment enables. ask puts each write to the user.
func New(ask Approver) *Set {
	s := NewSet(ask)
	registerTools(s)
	registerResources(s)
	return s
}

// NewSet is an empty Set, to Add tools to.
func NewSet(ask Approver) *Set { return &Set{ask: ask} }

// Add registers a tool. In is a struct whose json and jsonschema tags describe
// the arguments; ones that do not match never reach the handler.
func Add[In any](s *Set, t Tool, handle func(context.Context, In) (string, error)) {
	if t.Schema == nil {
		schema, err := jsonschema.For[In](nil)
		if err != nil {
			panic(fmt.Sprintf("tool %s: %v", t.Name, err))
		}
		t.Schema = schema
	}
	resolved, err := t.Schema.Resolve(nil)
	if err != nil {
		panic(fmt.Sprintf("tool %s: %v", t.Name, err))
	}

	t.call = func(ctx context.Context, args json.RawMessage) (string, error) {
		// Validated as a map first: decoding straight into In would drop an
		// unknown argument in silence, and match a misspelt one by case.
		given := map[string]any{}
		if len(args) > 0 {
			if err := json.Unmarshal(args, &given); err != nil {
				return "", fmt.Errorf("the arguments are not a JSON object: %w", err)
			}
		}
		if err := resolved.Validate(given); err != nil {
			return "", fmt.Errorf("invalid arguments: %w", err)
		}
		var in In
		if len(args) > 0 {
			if err := json.Unmarshal(args, &in); err != nil {
				return "", fmt.Errorf("invalid arguments: %w", err)
			}
		}
		text, err := handle(ctx, in)
		if err == nil && text == "" {
			text = "(no output)" // the Messages API refuses an empty text block
		}
		return text, err
	}

	i, found := s.find(t.Name)
	if found {
		panic("tool " + t.Name + " is registered twice")
	}
	s.tools = slices.Insert(s.tools, i, &t)
}

// Tools lists them by name. The order is fixed because the list starts every
// prompt, and has to stay byte-identical for the cache.
func (s *Set) Tools() []*Tool { return s.tools }

// Tool is nil for one that is not registered.
func (s *Set) Tool(name string) *Tool {
	if i, found := s.find(name); found {
		return s.tools[i]
	}
	return nil
}

func (s *Set) find(name string) (int, bool) {
	return slices.BinarySearchFunc(s.tools, name, func(t *Tool, name string) int {
		return cmp.Compare(t.Name, name)
	})
}

// Call runs a tool. A write stops at requireApproval on its first run; once the
// user approves, it runs again from the top, so what it resolves then — the
// film behind an id, the item behind a queue row — is checked against what the
// user was shown.
func (s *Set) Call(ctx context.Context, name string, args json.RawMessage) (string, error) {
	t := s.Tool(name)
	if t == nil {
		return "", fmt.Errorf("there is no tool named %q", name)
	}

	text, err := t.call(ctx, args)
	var needs *needsApproval
	if !errors.As(err, &needs) {
		return text, err
	}
	if err := s.approve(ctx, needs.approval); err != nil {
		return "", err
	}
	return t.call(withApproved(ctx, needs.fingerprint), args)
}
