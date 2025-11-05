package util_test

import (
	"testing"

	"github.com/ronaldalds/testeaiqfome/pkg/util"
)

func TestPaginate(t *testing.T) {
	ArrayData := []string{"a", "b", "c", "d", "e"}
	var page uint = 1
	var limit uint = 2

	if err := util.Pagination(page, limit, &ArrayData); err != nil {
		t.Errorf("Paginate failed: %v", err)
	}
	if len(ArrayData) != int(limit) {
		t.Errorf("Paginate returned %d items, expected %d", len(ArrayData), limit)
	}
}
