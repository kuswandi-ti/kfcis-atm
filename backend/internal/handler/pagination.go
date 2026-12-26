package handler

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

const (
	defaultPageSize = 20
	minimumPageSize = 1
	maximumPageSize = 100
)

var (
	ErrInvalidPaginationQuery       = errors.New("pagination query is malformed")
	ErrPaginationPageSizeOutOfRange = errors.New("pageSize is outside the allowed range")
)

// PaginationQuery contains the approved page-size value and an opaque cursor.
// A nil cursor means the request did not provide the cursor parameter.
type PaginationQuery struct {
	PageSize int
	Cursor   *string
}

// ParsePaginationQuery validates the shared T-02.23 pagination parameters.
// Cursor contents remain opaque and are not interpreted or modified here.
func ParsePaginationQuery(r *http.Request) (PaginationQuery, error) {
	if r == nil || r.URL == nil {
		return PaginationQuery{}, ErrInvalidPaginationQuery
	}

	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return PaginationQuery{}, ErrInvalidPaginationQuery
	}

	result := PaginationQuery{PageSize: defaultPageSize}
	if _, ok := values["pageSize"]; ok {
		parsed, err := strconv.Atoi(values.Get("pageSize"))
		if err != nil {
			return PaginationQuery{}, ErrInvalidPaginationQuery
		}
		if parsed < minimumPageSize || parsed > maximumPageSize {
			return PaginationQuery{}, ErrPaginationPageSizeOutOfRange
		}
		result.PageSize = parsed
	}

	if _, ok := values["cursor"]; ok {
		cursor := values.Get("cursor")
		result.Cursor = &cursor
	}

	return result, nil
}
