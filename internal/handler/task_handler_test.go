package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"task-management-api/internal/handler"
	"task-management-api/internal/repository"
	"task-management-api/internal/service"
)

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	svc := service.NewTaskService(repository.NewMemoryTaskRepository())
	return handler.NewRouter(svc)
}

// do sends a request through the full stack (router -> handler -> service -> repository).
func do(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("response is not a JSON object: %q", w.Body.String())
	}
	return m
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	e, _ := decode(t, w)["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

func TestCreateTask_201(t *testing.T) {
	r := newRouter()
	w := do(r, "POST", "/api/v1/tasks", `{"title":"Learn Gin","description":"Read the docs"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/api/v1/tasks/1" {
		t.Errorf("Location = %q", loc)
	}
	body := decode(t, w)
	if body["status"] != "pending" || body["id"].(float64) != 1 || body["created_at"] == "" {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestCreateTask_400(t *testing.T) {
	r := newRouter()
	tests := []struct{ name, body, code string }{
		{"missing title", `{"description":"x"}`, "VALIDATION_FAILED"},
		{"blank title", `{"title":"   "}`, "INVALID_INPUT"},
		{"bad status", `{"title":"A","status":"done"}`, "VALIDATION_FAILED"},
		{"malformed json", `{"title":`, "INVALID_JSON"},
		{"wrong type", `{"title":123}`, "INVALID_JSON"},
		{"empty body", ``, "INVALID_JSON"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := do(r, "POST", "/api/v1/tasks", tc.body)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", w.Code)
			}
			if got := errorCode(t, w); got != tc.code {
				t.Errorf("code = %q, want %q", got, tc.code)
			}
		})
	}
}

func TestCreateTask_DuplicateTitle_409(t *testing.T) {
	r := newRouter()
	do(r, "POST", "/api/v1/tasks", `{"title":"Same"}`)
	w := do(r, "POST", "/api/v1/tasks", `{"title":"same"}`)

	if w.Code != http.StatusConflict || errorCode(t, w) != "DUPLICATE_TITLE" {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestListTasks(t *testing.T) {
	r := newRouter()

	w := do(r, "GET", "/api/v1/tasks", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty list: %d %q", w.Code, w.Body.String())
	}

	do(r, "POST", "/api/v1/tasks", `{"title":"One"}`)
	do(r, "POST", "/api/v1/tasks", `{"title":"Two"}`)
	w = do(r, "GET", "/api/v1/tasks", "")

	var tasks []map[string]any
	json.Unmarshal(w.Body.Bytes(), &tasks)
	if w.Code != http.StatusOK || len(tasks) != 2 {
		t.Fatalf("got %d with %d tasks", w.Code, len(tasks))
	}
}

func TestGetTask(t *testing.T) {
	r := newRouter()
	do(r, "POST", "/api/v1/tasks", `{"title":"Find me"}`)

	if w := do(r, "GET", "/api/v1/tasks/1", ""); w.Code != http.StatusOK {
		t.Errorf("existing task: status = %d, want 200", w.Code)
	}
	if w := do(r, "GET", "/api/v1/tasks/99", ""); w.Code != http.StatusNotFound || errorCode(t, w) != "TASK_NOT_FOUND" {
		t.Errorf("missing task: got %d %s", w.Code, w.Body.String())
	}
	for _, id := range []string{"abc", "0", "-5"} {
		if w := do(r, "GET", "/api/v1/tasks/"+id, ""); w.Code != http.StatusBadRequest {
			t.Errorf("id %q: status = %d, want 400", id, w.Code)
		}
	}
}

func TestUpdateTask(t *testing.T) {
	r := newRouter()
	do(r, "POST", "/api/v1/tasks", `{"title":"Draft"}`)

	w := do(r, "PUT", "/api/v1/tasks/1", `{"title":"Final","description":"done","status":"completed"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body.String())
	}
	if b := decode(t, w); b["title"] != "Final" || b["status"] != "completed" {
		t.Errorf("unexpected body: %v", b)
	}

	if w := do(r, "PUT", "/api/v1/tasks/1", `{"title":"Final"}`); w.Code != http.StatusBadRequest {
		t.Errorf("missing status: status = %d, want 400", w.Code)
	}
	if w := do(r, "PUT", "/api/v1/tasks/99", `{"title":"X","status":"pending"}`); w.Code != http.StatusNotFound {
		t.Errorf("missing task: status = %d, want 404", w.Code)
	}
}

func TestDeleteTask(t *testing.T) {
	r := newRouter()
	do(r, "POST", "/api/v1/tasks", `{"title":"Remove me"}`)

	w := do(r, "DELETE", "/api/v1/tasks/1", "")
	if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Fatalf("delete: %d %q", w.Code, w.Body.String())
	}
	if w := do(r, "GET", "/api/v1/tasks/1", ""); w.Code != http.StatusNotFound {
		t.Errorf("after delete: status = %d, want 404", w.Code)
	}
	if w := do(r, "DELETE", "/api/v1/tasks/1", ""); w.Code != http.StatusNotFound {
		t.Errorf("second delete: status = %d, want 404", w.Code)
	}
}

func TestUnknownRouteAndMethod_UseStandardErrorFormat(t *testing.T) {
	r := newRouter()

	if w := do(r, "GET", "/api/v1/unknown", ""); w.Code != http.StatusNotFound || errorCode(t, w) != "ROUTE_NOT_FOUND" {
		t.Errorf("unknown route: %d %s", w.Code, w.Body.String())
	}
	if w := do(r, "PATCH", "/api/v1/tasks/1", `{}`); w.Code != http.StatusMethodNotAllowed || errorCode(t, w) != "METHOD_NOT_ALLOWED" {
		t.Errorf("wrong method: %d %s", w.Code, w.Body.String())
	}
}
