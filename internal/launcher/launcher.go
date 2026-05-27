package launcher

import (
	"context"

	"github.com/jovenxyz/go-agent-workspace/internal/pipeline"
)

// Launcher executes the final "run something" step of the pipeline.
type Launcher interface {
	Launch(ctx context.Context, ec *pipeline.ExecutionContext) error
}
