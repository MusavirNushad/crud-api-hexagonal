package transport

import (
	"net/http"

	"github.com/MusavirNushad/crud_api_hex/internal/categories/application"

	"github.com/MusavirNushad/crud_api_hex/pkg/serializer"
)


type CategoryHandler struct {
svc application.CategoryService
}

func NewCategoryHandler(svc application.CategoryService) CategoryHandler {
	return CategoryHandler{
		svc: svc,
	}
}




func (h *CategoryHandler) ListCategory(w http.ResponseWriter, r *http.Request) {
	context := r.Context()

	category , err := h.svc.ListCategory(context)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	categoryResponse := make([]CategoryResponseDTO, len(category))
	for i, cat := range category {
		categoryResponse[i] = CategoryResponseDTO{
			Id: cat.ID().ToInt(),
			Name: cat.Name().ToString(),
		}
	}

	err = serializer.Write(w, http.StatusOK, categoryResponse)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	context := r.Context()
	var categoryDTO CreateCategoryRequestDTO
	err := serializer.Read(r, &categoryDTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	category, err := categoryDTO.MapToDomain()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = h.svc.CreateCategory(context, *category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = serializer.Write(w, http.StatusCreated, "Category created successfully")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
	

