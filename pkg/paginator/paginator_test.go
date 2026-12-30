package paginator

import (
	"context"
	"math"
	"nova-api/pkg/validator"
	"testing"
)

type testQuery struct{ offset, limit, calls int }

func (q *testQuery) Count(context.Context) (int, error) { q.calls++; return 100, nil }
func (q *testQuery) Offset(n int) *testQuery            { q.offset = n; return q }
func (q *testQuery) Limit(n int) *testQuery             { q.limit = n; return q }
func (q *testQuery) All(context.Context) ([]int, error) { return []int{}, nil }
func TestPageBounds(t *testing.T) {
	q := new(testQuery)
	for _, tc := range [][2]int{{1, MaxSize + 1}, {math.MaxInt, 2}} {
		if _, _, err := Paginate(t.Context(), q, tc[0], tc[1]); !validator.IsRequestError(err) || q.calls != 0 {
			t.Fatal(err, q)
		}
	}
	for _, tc := range [][4]int{{0, 0, 0, 10}, {2, 25, 25, 25}, {1, 100, 0, 100}} {
		if _, _, err := Paginate(t.Context(), q, tc[0], tc[1]); err != nil || q.offset != tc[2] || q.limit != tc[3] {
			t.Fatal(err, q)
		}
	}
}
