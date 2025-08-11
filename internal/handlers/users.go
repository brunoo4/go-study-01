package handlers

import (
	"encoding/json"
	"net/http"

	"go-study-01/internal/response"
	"go-study-01/internal/store"
	"go-study-01/internal/validate"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	userRepo store.UserRepo
}

func NewUsers(r store.UserRepo) UserHandler {
	 return UserHandler{
		userRepo: r,
	}
}

type UserIn struct {
	Name  string `json:"name" validate:"required,min=2,max=120"`
	Email string `json:"email" validate:"required,email"`
}

func (h UserHandler) List(w http.ResponseWriter, r *http.Request) {
	us, err := h.userRepo.List(r.Context())
	if err != nil { response.Error(w, http.StatusInternalServerError, "db error"); return }
	response.JSON(w, http.StatusOK, us)
}

func (h UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in UserIn
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json"); return
	}
	if err := validate.Struct(in); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error()); return
	}
	u, err := h.userRepo.Create(r.Context(), in.Name, in.Email)
	if err != nil { response.Error(w, http.StatusConflict, err.Error()); return }
	response.JSON(w, http.StatusCreated, u)
}

func (h UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u, err := h.userRepo.Get(r.Context(), id)
	if err == store.ErrNotFound {
		response.Error(w, http.StatusNotFound, "user not found"); return
	}
	if err != nil { response.Error(w, http.StatusInternalServerError, "db error"); return }
	response.JSON(w, http.StatusOK, u)
}

func (h UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var in UserIn
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json"); return
	}
	if err := validate.Struct(in); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error()); return
	}
	u, err := h.userRepo.Update(r.Context(), id, in.Name, in.Email)
	if err == store.ErrNotFound {
		response.Error(w, http.StatusNotFound, "user not found"); return
	}
	if err != nil { response.Error(w, http.StatusInternalServerError, "db error"); return }
	response.JSON(w, http.StatusOK, u)
}

func (h UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.userRepo.Delete(r.Context(), id); err == store.ErrNotFound {
		response.Error(w, http.StatusNotFound, "user not found"); return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "db error"); return
	}
	response.JSON(w, http.StatusNoContent, nil)
}
