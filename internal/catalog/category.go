package catalog

type Category struct {
	code string
	name string
}

func NewCategory(code string, name string) Category {
	return Category{
		code: code,
		name: name,
	}
}

func (c Category) Code() string {
	return c.code
}

func (c Category) Name() string {
	return c.name
}
