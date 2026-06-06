package controller_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/controller"
	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/domain"
	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/repository"
	_ "github.com/mattn/go-sqlite3"
)

func TestNoteCRUD(t *testing.T) {
	handler := newTestHandler(t)
	var created domain.Note

	t.Run("create a note", func(t *testing.T) {
		created = requestNote(t, handler, http.MethodPost, "/notes", `{"title":"Study MVC","content":"Build the challenge"}`, http.StatusCreated)
		if created.ID == 0 || created.Title != "Study MVC" || created.CreatedAt.IsZero() {
			t.Fatalf("unexpected created note: %+v", created)
		}
	})

	t.Run("list all notes", func(t *testing.T) {
		response := doRequest(t, handler, http.MethodGet, "/notes", "", http.StatusOK)
		var notes []domain.Note
		decodeResponse(t, response, &notes)
		if len(notes) != 1 || notes[0] != created {
			t.Fatalf("unexpected note list: %+v", notes)
		}
	})

	t.Run("find a note by ID", func(t *testing.T) {
		found := requestNote(t, handler, http.MethodGet, "/notes/"+idString(created.ID), "", http.StatusOK)
		if found != created {
			t.Fatalf("found note differs from created note: got %+v, want %+v", found, created)
		}
	})

	t.Run("update a note", func(t *testing.T) {
		updated := requestNote(t, handler, http.MethodPut, "/notes/"+idString(created.ID), `{"title":"Study DI","content":"Finish the API"}`, http.StatusOK)
		if updated.Title != "Study DI" || updated.Content != "Finish the API" || updated.CreatedAt != created.CreatedAt {
			t.Fatalf("unexpected updated note: %+v", updated)
		}
		created = updated
	})

	t.Run("delete a note", func(t *testing.T) {
		response := doRequest(t, handler, http.MethodDelete, "/notes/"+idString(created.ID), "", http.StatusNoContent)
		response.Body.Close()
	})

	t.Run("confirm deleted note is not found", func(t *testing.T) {
		doRequest(t, handler, http.MethodGet, "/notes/"+idString(created.ID), "", http.StatusNotFound).Body.Close()
	})
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	handler := newTestHandler(t)

	response := doRequest(t, handler, http.MethodPost, "/notes", `{"title":"","content":"content"}`, http.StatusBadRequest)
	response.Body.Close()

	response = doRequest(t, handler, http.MethodPost, "/notes", `{invalid}`, http.StatusBadRequest)
	response.Body.Close()
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })

	noteRepository := repository.NewSqliteRepository(db)
	if err := noteRepository.CreateSchema(context.Background()); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	controller.NewNoteController(noteRepository).RegisterRoutes(mux)
	return mux
}

func requestNote(t *testing.T, handler http.Handler, method, path, body string, status int) domain.Note {
	t.Helper()

	response := doRequest(t, handler, method, path, body, status)
	var note domain.Note
	decodeResponse(t, response, &note)
	return note
}

func doRequest(t *testing.T, handler http.Handler, method, path, body string, expectedStatus int) *http.Response {
	t.Helper()

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	response := recorder.Result()
	if response.StatusCode != expectedStatus {
		response.Body.Close()
		t.Fatalf("%s %s returned status %d, want %d", method, path, response.StatusCode, expectedStatus)
	}
	return response
}

func decodeResponse(t *testing.T, response *http.Response, target any) {
	t.Helper()
	defer response.Body.Close()

	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		t.Fatal(err)
	}
}

func idString(id int64) string {
	return strconv.FormatInt(id, 10)
}
