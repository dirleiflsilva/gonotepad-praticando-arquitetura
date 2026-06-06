package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/domain"
	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/repository"
)

type NoteController struct {
	repository repository.NoteRepository
}

type noteInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewNoteController(repository repository.NoteRepository) *NoteController {
	return &NoteController{repository: repository}
}

func (c *NoteController) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /notes", c.Create)
	mux.HandleFunc("GET /notes", c.FindAll)
	mux.HandleFunc("GET /notes/{id}", c.FindByID)
	mux.HandleFunc("PUT /notes/{id}", c.Update)
	mux.HandleFunc("DELETE /notes/{id}", c.Delete)
}

func (c *NoteController) Create(w http.ResponseWriter, r *http.Request) {
	input, ok := decodeInput(w, r)
	if !ok {
		return
	}

	note, err := c.repository.Create(r.Context(), domain.Note{
		Title:   input.Title,
		Content: input.Content,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create note")
		return
	}

	writeJSON(w, http.StatusCreated, note)
}

func (c *NoteController) FindAll(w http.ResponseWriter, r *http.Request) {
	notes, err := c.repository.FindAll(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list notes")
		return
	}

	writeJSON(w, http.StatusOK, notes)
}

func (c *NoteController) FindByID(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}

	note, err := c.repository.FindByID(r.Context(), id)
	if err != nil {
		handleRepositoryError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func (c *NoteController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}

	input, ok := decodeInput(w, r)
	if !ok {
		return
	}

	note, err := c.repository.Update(r.Context(), domain.Note{
		ID:      id,
		Title:   input.Title,
		Content: input.Content,
	})
	if err != nil {
		handleRepositoryError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func (c *NoteController) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}

	if err := c.repository.Delete(r.Context(), id); err != nil {
		handleRepositoryError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeInput(w http.ResponseWriter, r *http.Request) (noteInput, bool) {
	var input noteInput
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return noteInput{}, false
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)
	if input.Title == "" || input.Content == "" {
		writeError(w, http.StatusBadRequest, "title and content are required")
		return noteInput{}, false
	}

	return input, true
}

func noteID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid note id")
		return 0, false
	}
	return id, true
}

func handleRepositoryError(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrNoteNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
