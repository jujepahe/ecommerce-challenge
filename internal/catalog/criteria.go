package catalog

const (
	defaultOffset = 0
	defaultLimit  = 10
	minLimit      = 1
	maxLimit      = 100
)

type Criteria struct {
	offset int
	limit  int
}

type options struct {
	offset int
	limit  int
}

type Option func(o *options) error

func WithOffset(offset *int) Option {
	return func(o *options) error {
		if offset != nil {
			o.offset = *offset
		}
		return nil
	}
}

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
		offset: opts.offset,
		limit:  opts.limit,
	}, nil
}

func (c Criteria) Offset() int {
	return c.offset
}

func (c Criteria) Limit() int {
	return c.limit
}

func CriteriaFromProductsQuery(q *ListProductsQuery) (*Criteria, error) {
	if q == nil {
		return NewCriteria()
	}

	return NewCriteria(
		WithOffset(q.Offset),
		WithLimit(q.Limit),
	)
}
