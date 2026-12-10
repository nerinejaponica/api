// Package setting HOLDS THE SITE SETTINGS, A FLAT LIST OF KEY AND TEXT VALUE THAT THE FRONTEND READS
package setting

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/validate"
)

var keyPattern = regexp.MustCompile(`^[a-z0-9_]+$`)

// SaveRequest IS THE BODY OF THE ADMIN ENDPOINT, EVERY KEY IN IT IS ADDED OR REPLACED AND THE KEYS LEFT OUT STAY AS THEY ARE
type SaveRequest struct {
	Settings map[string]string `json:"settings"`
}

func (req *SaveRequest) Normalize() {
	for key, value := range req.Settings {
		req.Settings[key] = strings.TrimSpace(value)
	}
}

func (req SaveRequest) Validate() map[string]string {
	errs := map[string]string{}
	// A LIST LEFT OUT, EMPTY, OR TOO LONG IS ONE ERROR ON THE FIELD
	switch {
	case len(req.Settings) == 0:
		errs["settings"] = constant.MsgFieldRequired
		return errs
	case len(req.Settings) > maxItems:
		errs["settings"] = fmt.Sprintf(constant.MsgMaxItemsFmt, maxItems)
		return errs
	}
	// EACH KEY AND VALUE GETS ITS OWN ERROR UNDER settings.<key>
	for key, value := range req.Settings {
		field := "settings." + key
		if key == "" || len(key) > keyMaxLen || !keyPattern.MatchString(key) {
			errs[field] = constant.MsgSettingKeyFormat
			continue
		}
		validate.RequiredText(errs, field, value, valueMaxLen)
	}
	return errs
}

// Response IS EVERY SETTING AS ONE OBJECT OF KEY AND VALUE, IT IS {} WHEN THERE IS NONE
type Response struct {
	Data map[string]string `json:"data"`
}

// Service READS AND WRITES THE SETTINGS
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) Service {
	return Service{q: q}
}

// List READS EVERY SETTING
func (s Service) List(ctx context.Context) (Response, error) {
	rows, err := s.q.ListSiteSettings(ctx)
	if err != nil {
		return Response{}, fmt.Errorf("list site settings: %w", err)
	}
	data := make(map[string]string, len(rows))
	for _, row := range rows {
		data[row.Key] = row.Value
	}
	return Response{Data: data}, nil
}

// Save ADDS OR REPLACES THE KEYS OF THE REQUEST IN ONE STATEMENT, THEN READS EVERY SETTING
func (s Service) Save(ctx context.Context, req SaveRequest) (Response, error) {
	// SORT THE KEYS SO THE STATEMENT ALWAYS GETS THE SAME ORDER
	keys := make([]string, 0, len(req.Settings))
	for key := range req.Settings {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	values := make([]string, len(keys))
	for i, key := range keys {
		values[i] = req.Settings[key]
	}

	err := s.q.UpsertSiteSettings(ctx, db.UpsertSiteSettingsParams{Keys: keys, Values: values})
	if err != nil {
		return Response{}, fmt.Errorf("upsert site settings: %w", err)
	}
	return s.List(ctx)
}

// Handler SERVES THE PUBLIC READ AND THE ADMIN WRITE
type Handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return Handler{service: service}
}

func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.get)
	return r
}

func (h Handler) AdminRoutes() chi.Router {
	r := chi.NewRouter()
	r.Put("/", h.put)
	return r
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.List(r.Context())
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h Handler) put(w http.ResponseWriter, r *http.Request) {
	req, ok := httpx.DecodeSave[SaveRequest](w, r)
	if !ok {
		return
	}
	if httpx.Invalid(w, constant.MsgSettingsInvalid, req.Validate()) {
		return
	}
	res, err := h.service.Save(r.Context(), req)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
