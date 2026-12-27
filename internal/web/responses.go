package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	auth "github.com/datasektionen/GO-auth-yourself"
	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/model"
)

type errorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Details any    `json:"details"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	var response errorEnvelope
	response.Error.Code = code
	response.Error.Message = message
	_ = json.NewEncoder(w).Encode(response)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decodeBody(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(target); err != nil {
			return err
		}
		if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
			return errors.New("request body must contain one JSON value")
		}
		return nil
	}
	if err := r.ParseForm(); err != nil {
		return err
	}
	values := make(map[string]string, len(r.PostForm))
	for key := range r.PostForm {
		values[key] = r.FormValue(key)
	}
	data, err := json.Marshal(values)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func (s *Server) respond(w http.ResponseWriter, r *http.Request, status int, value any, redirect string) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Redirect(w, r, redirect, http.StatusSeeOther)
		return
	}
	writeJSON(w, status, value)
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, name, title string, data any) {
	info, loggedIn := auth.FromContext(r.Context())
	page := map[string]any{"Title": title, "User": info, "LoggedIn": loggedIn, "EmailLogin": isEmailIdentity(r.Context()), "SystemAdmin": s.isSystemAdmin(r.Context()), "Data": data}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, page); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "Unable to render page")
	}
}

func (s *Server) handleStoreError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, database.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "The requested resource was not found")
	case errors.Is(err, database.ErrConflict):
		writeError(w, http.StatusConflict, "CONFLICT", "The request is no longer pending or already exists")
	default:
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "The request could not be completed")
	}
	return true
}

func parseRequestID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("requestID"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Request ID must be a positive integer")
		return 0, false
	}
	return id, true
}

func validMotivation(value string) bool { return len([]rune(value)) >= 3 && len([]rune(value)) <= 2000 }

func listPath(list model.List) string {
	return "/lists/" + url.PathEscape(list.Domain) + "/" + url.PathEscape(list.ID)
}
