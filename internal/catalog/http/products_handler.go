package http

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

func ListProductHandler(service *catalog.ProductService) http.HandlerFunc {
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

		res, err := service.ListProducts(r.Context(), &catalog.ListProductsQuery{
			Offset: offset,
			Limit:  limit,
		})
		if err != nil {
			ErrorResponseFromError(w, err)
			return
		}

		OKResponse(w, res)
	}
}

func GetProductHandler(service *catalog.ProductService) http.HandlerFunc {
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

func getIntQueryParam(r *http.Request, param string) (*int, error) {
	offsetParam := r.URL.Query().Get(param)

	if offsetParam == "" {
		return nil, nil
	}

	offsetNum, err := strconv.Atoi(offsetParam)
	if err != nil {
		// ErrorResponse(w, http.StatusBadRequest, "offset must be a number")
		return nil, err
	}

	return &offsetNum, nil
}
