package http

import (
	"net/http"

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
		res, err := service.ListProducts(r.Context())
		if err != nil {
			ErrorResponse(w, http.StatusInternalServerError, err.Error())
			return
		}

		OKResponse(w, mapListProductsToDTO(res))
	}
}
