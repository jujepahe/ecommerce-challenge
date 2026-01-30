package http

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

type listProductDTO struct {
	Products []listedProductDTO `json:"products"`
}

type listedProductDTO struct {
	Code  string  `json:"code"`
	Price float64 `json:"price"`
}

func mapListedProductToDTO(p catalog.ListedProduct) listedProductDTO {
	return listedProductDTO{
		Code:  p.Code,
		Price: p.Price.InexactFloat64(),
	}
}

func mapListProductsToDTO(res *catalog.ListProductsResponse) listProductDTO {
	products := make([]listedProductDTO, len(res.Products))
	for i, p := range res.Products {
		products[i] = mapListedProductToDTO(p)
	}

	return listProductDTO{
		Products: products,
	}
}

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

		OKResponse(w, mapListProductsToDTO(res))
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
