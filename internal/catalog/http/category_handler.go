package http

import (
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

func ListCategoriesHandler(service *catalog.CategoryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res, err := service.ListCategories(r.Context())
		if err != nil {
			ErrorResponseFromError(w, err)
			return
		}

		OKResponse(w, res)
	}
}

func CreateCategoryHandler(service *catalog.CategoryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type createCategoryBody struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}

		var body createCategoryBody

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			ErrorResponse(w, http.StatusBadRequest, "invalid body")
			return
		}
		defer r.Body.Close()

		err := service.CreateCategory(r.Context(), catalog.CreateCategoryCommand{
			Code: body.Code,
			Name: body.Name,
		})
		if err != nil {
			ErrorResponseFromError(w, err)
			return
		}

		CreatedResponse(w)
	}
}
