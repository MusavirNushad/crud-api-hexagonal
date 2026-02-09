package pagination

import (
	"net/url"
	"strconv"
)

func CalculatePagination(query_params url.Values) (int, int) {
	var Limit int
	var Cursor int
	if len(query_params) > 0 {
		limit, ok := query_params["limit"]
		if !ok || len(limit) < 1 {
			Limit = 10
		} else {
			l, err := strconv.Atoi(limit[0])
			if err != nil {
				Limit = 10
			} else {
				if l > 100 || l < 1 {
					Limit = 10
				}
				Limit = l
			}
		}
		cursor, ok := query_params["cursor"]
		if !ok || len(cursor) < 1 {
			Cursor = 0
		} else {
			c, err := strconv.Atoi(cursor[0])
			if err != nil {
				Cursor = 0
			} else {
				Cursor = c
			}
		}
	} else {
		Limit = 10
		Cursor = 0
	}
	return Limit, Cursor
}
