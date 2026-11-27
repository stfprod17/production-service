package product

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	grpcProduct "production_service/internal/controller/grpc/v1/product"
	"production_service/internal/domain/product/model"
	jwt "production_service/pkg/api/jwt"
	"strconv"
	"strings"
	"time"
)

type Service interface {
	All(context.Context, uint64, uint64, model.ListOptions) ([]model.Product, error)
	Create(context.Context, grpcProduct.CreateProductDTO) (model.Product, error)
	Get(context.Context, string) (model.Product, error)
	Update(context.Context, string, grpcProduct.CreateProductDTO) (model.Product, error)
	Delete(context.Context, string) error
}
type Handler struct {
	service       Service
	tokens        *jwt.Service
	adminEmail    string
	adminPassword string
}

func NewHandler(s Service, email, password string) *Handler {
	return &Handler{service: s, tokens: jwt.New(password), adminEmail: email, adminPassword: password}
}
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if e := json.NewDecoder(r.Body).Decode(&in); e != nil {
		writeError(w, 400, e)
		return
	}
	if in.Email != h.adminEmail || in.Password != h.adminPassword {
		writeError(w, 401, errors.New("invalid credentials"))
		return
	}
	token, e := h.tokens.Issue(in.Email, 24*time.Hour)
	if e != nil {
		writeError(w, 500, e)
		return
	}
	writeJSON(w, 200, map[string]string{"token": token})
}
func (h *Handler) authorized(r *http.Request) bool {
	v := r.Header.Get("Authorization")
	if !strings.HasPrefix(v, "Bearer ") {
		return false
	}
	_, e := h.tokens.Verify(strings.TrimPrefix(v, "Bearer "))
	return e == nil
}
func (h *Handler) All(w http.ResponseWriter, r *http.Request) {
	l, o := uint64(20), uint64(0)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, e := strconv.ParseUint(v, 10, 64); e == nil {
			l = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, e := strconv.ParseUint(v, 10, 64); e == nil {
			o = n
		}
	}
	opt := model.ListOptions{Name: r.URL.Query().Get("name"), Description: r.URL.Query().Get("description"), CategoryID: r.URL.Query().Get("category_id"), Sort: r.URL.Query().Get("sort"), Desc: r.URL.Query().Get("order") == "desc"}
	items, e := h.service.All(r.Context(), l, o, opt)
	if e != nil {
		writeError(w, 500, e)
		return
	}
	writeJSON(w, 200, items)
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.authorized(r) {
		writeError(w, 401, errors.New("authorization required"))
		return
	}
	var d grpcProduct.CreateProductDTO
	if e := json.NewDecoder(r.Body).Decode(&d); e != nil {
		writeError(w, 400, e)
		return
	}
	if e := d.Validate(); e != nil {
		writeError(w, 400, e)
		return
	}
	item, e := h.service.Create(r.Context(), d)
	if e != nil {
		writeError(w, 500, e)
		return
	}
	writeJSON(w, 201, item)
}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/products/")
	item, e := h.service.Get(r.Context(), id)
	if e != nil {
		writeError(w, 404, e)
		return
	}
	writeJSON(w, 200, item)
}
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.authorized(r) {
		writeError(w, 401, errors.New("authorization required"))
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/products/")
	var d grpcProduct.CreateProductDTO
	if e := json.NewDecoder(r.Body).Decode(&d); e != nil {
		writeError(w, 400, e)
		return
	}
	if e := d.Validate(); e != nil {
		writeError(w, 400, e)
		return
	}
	item, e := h.service.Update(r.Context(), id, d)
	if e != nil {
		writeError(w, 404, e)
		return
	}
	writeJSON(w, 200, item)
}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.authorized(r) {
		writeError(w, 401, errors.New("authorization required"))
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/products/")
	if e := h.service.Delete(r.Context(), id); e != nil {
		writeError(w, 404, e)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, e error) {
	writeJSON(w, status, map[string]string{"error": e.Error()})
}
