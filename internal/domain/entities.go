package domain

type CursorDirection string

const (
	CursorNext CursorDirection = "next"
	CursorPrev CursorDirection = "prev"
)

type CursorPaginationParams struct {
	Cursor    *string         // encoded cursor — nil means first page
	Limit     int             // page size
	Direction CursorDirection // next or prev
}

type Address struct {
	Lane1   string
	Lane2   string
	City    string
	State   string
	Pincode string
	Country string
}
