package catalog

type Criteria struct {
	Offset int
	Limit  int
}

func NewCriteria(offset, limit *int) (Criteria, error) {
	const (
		defaultOffset = 0
		defaultLimit  = 10
		minLimit      = 1
		maxLimit      = 100
	)

	c := Criteria{
		Offset: defaultOffset,
		Limit:  defaultLimit,
	}

	if offset != nil {
		c.Offset = *offset
	}

	if limit != nil {
		if *limit < minLimit || *limit > maxLimit {
			return Criteria{}, NewValidationError("limit must be between 1 and 100")
		}
		c.Limit = *limit
	}

	return c, nil
}
