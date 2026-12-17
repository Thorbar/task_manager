package task

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"task-manager/backend-go/internal/auth"
	"task-manager/backend-go/internal/httpx"
	"task-manager/backend-go/models"
	"unicode/utf8"
)

type Handler struct{ DB *sql.DB }

const selectTask = `SELECT t.id, t.user_id, u.username, t.title, COALESCE(t.description,''), t.status, t.created_at
	FROM tasks t JOIN users u ON u.id = t.user_id`

type scanner interface{ Scan(...any) error }

func scanTask(row scanner) (models.Task, error) {
	var t models.Task
	err := row.Scan(&t.ID, &t.UserID, &t.Username, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	return t, err
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserIDFromContext(r.Context())
	rows, err := h.DB.QueryContext(r.Context(), selectTask+" WHERE t.user_id = ? ORDER BY t.created_at DESC,t.id DESC", uid)
	if err != nil {
		httpx.Error(w, 500, "errorFetchingTasks")
		return
	}
	defer rows.Close()
	tasks := make([]models.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			httpx.Error(w, 500, "errorFetchingTasks")
			return
		}
		tasks = append(tasks, t)
	}
	if rows.Err() != nil {
		httpx.Error(w, 500, "errorFetchingTasks")
		return
	}
	httpx.JSON(w, 200, map[string]any{"tasks": tasks})
}

type input struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (in *input) valid() bool {
	in.Title, in.Description = strings.TrimSpace(in.Title), strings.TrimSpace(in.Description)
	return in.Title != "" && utf8.RuneCountInString(in.Title) <= 255 &&
		utf8.RuneCountInString(in.Description) <= 4000 && (in.Status == "pending" || in.Status == "completed")
}
func taskID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		httpx.Error(w, 400, "invalidData")
		return 0, false
	}
	return id, true
}

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserIDFromContext(r.Context())
	var in input
	err := httpx.Decode(w, r, &in)
	if in.Status == "" {
		in.Status = "pending"
	}
	if err != nil || !in.valid() {
		httpx.Error(w, 400, "invalidTask")
		return
	}
	res, err := h.DB.ExecContext(r.Context(), `INSERT INTO tasks (title,description,status,user_id) VALUES (?,?,?,?)`, in.Title, in.Description, in.Status, uid)
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	h.sendTask(w, r, id, uid, 201)
}

func (h Handler) sendTask(w http.ResponseWriter, r *http.Request, id int64, uid, status int) {
	t, err := scanTask(h.DB.QueryRowContext(r.Context(), selectTask+" WHERE t.id = ? AND t.user_id = ?", id, uid))
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "taskNotFound")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	httpx.JSON(w, status, t)
}

func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserIDFromContext(r.Context())
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	var in input
	if httpx.Decode(w, r, &in) != nil || !in.valid() {
		httpx.Error(w, 400, "invalidTask")
		return
	}
	_, err := h.DB.ExecContext(r.Context(), `UPDATE tasks SET title=?,description=?,status=? WHERE id=? AND user_id=?`, in.Title, in.Description, in.Status, id, uid)
	if err != nil {
		httpx.Error(w, 500, "errorUpdating")
		return
	}
	h.sendTask(w, r, int64(id), uid, 200)
}

func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.UserIDFromContext(r.Context())
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	res, err := h.DB.ExecContext(r.Context(), `DELETE FROM tasks WHERE id=? AND user_id=?`, id, uid)
	if err != nil {
		httpx.Error(w, 500, "errorDeleting")
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		httpx.Error(w, 500, "errorDeleting")
		return
	}
	if n == 0 {
		httpx.Error(w, 404, "taskNotFound")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
