package handler

import (
	"errors"
	"net/http/httptest"
	"testing"
)

func TestParsePaginationQuery(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		wantPageSize int
		wantCursor   *string
		wantErr      error
	}{
		{name: "defaults page size", wantPageSize: defaultPageSize},
		{name: "minimum page size", query: "pageSize=1", wantPageSize: 1},
		{name: "maximum page size", query: "pageSize=100", wantPageSize: 100},
		{name: "opaque cursor", query: "cursor=a%2Fb%2Bz", wantPageSize: defaultPageSize, wantCursor: stringPointer("a/b+z")},
		{name: "present empty cursor remains present", query: "cursor=", wantPageSize: defaultPageSize, wantCursor: stringPointer("")},
		{name: "page size below minimum", query: "pageSize=0", wantErr: ErrPaginationPageSizeOutOfRange},
		{name: "page size above maximum", query: "pageSize=101", wantErr: ErrPaginationPageSizeOutOfRange},
		{name: "noninteger page size", query: "pageSize=20.5", wantErr: ErrInvalidPaginationQuery},
		{name: "malformed query escape", query: "cursor=%ZZ", wantErr: ErrInvalidPaginationQuery},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/api/v1/loans?"+test.query, nil)
			got, err := ParsePaginationQuery(request)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("ParsePaginationQuery() error = %v, want %v", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsePaginationQuery() error = %v", err)
			}
			if got.PageSize != test.wantPageSize {
				t.Errorf("PageSize = %d, want %d", got.PageSize, test.wantPageSize)
			}
			if (got.Cursor == nil) != (test.wantCursor == nil) {
				t.Fatalf("Cursor presence = %t, want %t", got.Cursor != nil, test.wantCursor != nil)
			}
			if got.Cursor != nil && *got.Cursor != *test.wantCursor {
				t.Errorf("Cursor = %q, want %q", *got.Cursor, *test.wantCursor)
			}
		})
	}
}

func TestParsePaginationQueryRejectsMissingRequest(t *testing.T) {
	if _, err := ParsePaginationQuery(nil); !errors.Is(err, ErrInvalidPaginationQuery) {
		t.Fatalf("ParsePaginationQuery(nil) error = %v, want %v", err, ErrInvalidPaginationQuery)
	}
}

func stringPointer(value string) *string {
	return &value
}
