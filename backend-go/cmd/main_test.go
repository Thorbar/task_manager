package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	_ "modernc.org/sqlite"
	"net/http/httptest"
	"task-manager/backend-go/models"
	"testing"
	"time"
)

func TestAPI(t *testing.T) {
	t.Setenv("SMTP_USER", "")
	t.Setenv("SMTP_PASSWORD", "")
	t.Setenv("JWT_SECRET", "test-only-secret-with-at-least-32-characters")
	store, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	store.SetMaxOpenConns(1)
	_, err = store.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT UNIQUE, email TEXT UNIQUE, name TEXT,surname TEXT,password TEXT,created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,password_reset_token TEXT,password_reset_expiration TIMESTAMP);
	CREATE TABLE tasks (id INTEGER PRIMARY KEY,user_id INTEGER,title TEXT,description TEXT,status TEXT,created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP);`)
	if err != nil {
		t.Fatal(err)
	}
	mux := routes(store, "http://localhost:5173")
	request := func(method, path, token, body string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w.Body.Bytes()
	}
	register := func(username, email string) string {
		t.Helper()
		request("POST", "/api/register", "", `{"username":"`+username+`","email":"`+email+`","name":"Demo","surname":"User","password":"Secure!123"}`, 201)
		data := request("POST", "/api/login", "", `{"username":"`+username+`","password":"Secure!123"}`, 200)
		var login struct{ Token string }
		if json.Unmarshal(data, &login) != nil || login.Token == "" {
			t.Fatal("missing token")
		}
		return login.Token
	}
	a := register("alice", "alice@example.com")
	b := register("bob", "bob@example.com")
	request("GET", "/api/tasks", "", "", 401)
	if got := string(request("GET", "/api/tasks", a, "", 200)); got != "{\"tasks\":[]}\n" {
		t.Fatalf("empty list: %s", got)
	}
	request("POST", "/api/tasks", a, `{"title":"  "}`, 400)
	data := request("POST", "/api/tasks", a, `{"title":"First task","description":"Example","status":"pending"}`, 201)
	var task models.Task
	if json.Unmarshal(data, &task) != nil || task.ID != 1 {
		t.Fatalf("bad task: %s", data)
	}
	request("PUT", "/api/tasks/1", b, `{"title":"No","status":"completed"}`, 404)
	request("DELETE", "/api/tasks/1", b, "", 404)
	request("PUT", "/api/tasks/1", a, `{"title":"Done","status":"completed"}`, 200)
	request("PUT", "/api/user", a, `{"name":"New","surname":"Name"}`, 200)
	request("GET", "/api/user", a, "", 200)
	request("DELETE", "/api/tasks/1", a, "", 204)
	request("DELETE", "/api/tasks/1", a, "", 404)
	request("GET", "/health", "", "", 200)
	request("POST", "/api/forgot-password", "", `{"email":"alice@example.com"}`, 503)
	// Invalid and expired tokens do not change passwords.
	_, err = store.Exec("UPDATE users SET password_reset_expiration=? WHERE username=?", time.Now().Add(-time.Hour), "alice")
	if err != nil {
		t.Fatal(err)
	}
	request("POST", "/api/reset-password", "", `{"token":"0000000000000000000000000000000000000000000000000000000000000000","password":"Secure!456"}`, 400)
	raw := "1111111111111111111111111111111111111111111111111111111111111111"
	digest := sha256.Sum256([]byte(raw))
	_, err = store.Exec("UPDATE users SET password_reset_token=?,password_reset_expiration=? WHERE username=?", hex.EncodeToString(digest[:]), time.Now().UTC().Add(time.Hour), "alice")
	if err != nil {
		t.Fatal(err)
	}
	reset := `{"token":"` + raw + `","password":"Secure!456"}`
	request("POST", "/api/reset-password", "", reset, 200)
	request("POST", "/api/reset-password", "", reset, 400)
	request("POST", "/api/login", "", `{"username":"alice","password":"Secure!456"}`, 200)

}
