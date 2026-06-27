package service

import "imsdemo/internal/domain"

type CursorPaginationParams struct {
	Cursor    *string                // encoded cursor — nil means first page
	Limit     int                    // page size
	Direction domain.CursorDirection // next or prev
}
