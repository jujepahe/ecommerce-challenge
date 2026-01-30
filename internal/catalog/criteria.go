package catalog

const (
	defaultOffset = 0
	defaultLimit  = 10
	minLimit      = 1
	maxLimit      = 100
)

// Criteria defines a search specification.
type Criteria struct {
	offset  int
	limit   int
	filters []Filter
}

func (c Criteria) Offset() int {
	return c.offset
}

func (c Criteria) Limit() int {
	return c.limit
}

func (c Criteria) Filters() []Filter {
	return c.filters
}

// Filter defines a filter used within criteria
type Filter struct {
	Field string
	OP    string
	Value any
}

type options struct {
	offset  int
	limit   int
	filters []Filter
}

// Option define a func to set a criteria option
type Option func(o *options) error

// WithOffset adds offset to criteria.
func WithOffset(offset *int) Option {
	return func(o *options) error {
		if offset != nil {
			o.offset = *offset
		}
		return nil
	}
}

// WithLimit adds limit to criteria.
func WithLimit(limit *int) Option {
	return func(o *options) error {
		if limit == nil {
			return nil
		}

		if *limit < minLimit || *limit > maxLimit {
			return NewValidationError("limit must be between 1 and 100")
		}

		o.limit = *limit
		return nil
	}
}

// WithFilters adds filters to criteria.
func WithFilters(filters []Filter) Option {
	return func(o *options) error {
		o.filters = filters
		return nil
	}
}

func NewCriteria(optsFn ...Option) (*Criteria, error) {
	opts := options{
		offset: defaultOffset,
		limit:  defaultLimit,
	}

	for _, o := range optsFn {
		if err := o(&opts); err != nil {
			return nil, err
		}
	}

	return &Criteria{
		offset:  opts.offset,
		limit:   opts.limit,
		filters: opts.filters,
	}, nil
}

func CriteriaFromProductsQuery(q *ListProductsQuery) (*Criteria, error) {
	if q == nil {
		return NewCriteria()
	}

	return NewCriteria(
		WithOffset(q.Offset),
		WithLimit(q.Limit),
		WithFilters(q.Filters),
	)
}
