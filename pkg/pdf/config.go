package pdf

import (
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/core/entity"
)

// BuildConfig returns the PDF layout config (margins, page numbers)
func BuildConfig() *entity.Config {
	return config.NewBuilder().
		WithPageNumber().
		WithLeftMargin(10).
		// WithTopMargin(1).
		WithRightMargin(10).
		WithBottomMargin(10).
		Build()
}
