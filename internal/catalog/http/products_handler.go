package http

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/product"
)

func ListProductHandler(service *product.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		offset, err := getIntQueryParam(r, "offset")
		if err != nil {
			ErrorResponse(w, http.StatusBadRequest, "offset must be a number")
			return
		}

		limit, err := getIntQueryParam(r, "limit")
		if err != nil {
			ErrorResponse(w, http.StatusBadRequest, "limit must be a number")
			return
		}

		res, err := service.ListProducts(r.Context(), &product.ListProductsQuery{
			Offset:  offset,
			Limit:   limit,
			Filters: getFiltersFromQuery(r),
		})
		if err != nil {
			ErrorResponseFromError(w, err)
			return
		}

		OKResponse(w, res)
	}
}

func GetProductHandler(service *product.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		res, err := service.GetByCode(r.Context(), code)
		if err != nil {
			ErrorResponseFromError(w, err)
			return
		}

		OKResponse(w, res)
	}
}

func getFiltersFromQuery(r *http.Request) []catalog.Filter {
	filters := make([]catalog.Filter, 0, 2)
	category := r.URL.Query().Get("category")
	if category != "" {
		filters = append(filters, catalog.Filter{
			Field: "category",
			OP:    "EQ",
			Value: category,
		})
	}

	priceLt := r.URL.Query().Get("priceLt")
	if priceLt != "" {
		filters = append(filters, catalog.Filter{
			Field: "price",
			OP:    "LT",
			Value: priceLt,
		})
	}

	return filters
}

func getIntQueryParam(r *http.Request, param string) (*int, error) {
	paramStr := r.URL.Query().Get(param)

	if paramStr == "" {
		return nil, nil
	}

	paramInt, err := strconv.Atoi(paramStr)
	if err != nil {
		// ErrorResponse(w, http.StatusBadRequest, "offset must be a number")
		return nil, err
	}

	return &paramInt, nil
}
