package nodes

import (
	"context"

	gen "TestPackage/gen"
)

// REGISTRY DOCS — delete this block when done ─────────────────────────────────
// The comment directly above the function (no blank line before "func") is
// extracted at publish time and shown in the Axiom registry as this node's
// description. Write it as a plain sentence, not Go godoc syntax.
// Example: "Validates an incoming order request and returns a confirmation
// with a generated order ID and calculated total."

// TestNode TODO: replace with your description.
func TestNode(ctx context.Context, input *gen.TestInput) (*gen.TestOutput, error) {
	// TODO: implement TestNode
	return &gen.TestOutput{}, nil
}
