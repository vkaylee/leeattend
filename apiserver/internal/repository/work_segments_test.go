package repository

import (
	"strings"
	"testing"

	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

func TestSegmentWhereRequiresPublishedRevision(t *testing.T) {
	where, args := segmentWhere(api.WorkSegmentFilter{})
	if !strings.Contains(where, "r.state = 'published'") || len(args) != 0 {
		t.Fatalf("filter=%q args=%v, want published revisions only", where, args)
	}
}
