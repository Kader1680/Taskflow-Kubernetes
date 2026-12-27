package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

type Server struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

func main() {
	ctx := context.Background()
	dbURL := env("DATABASE_URL", "postgres://taskflow:taskflow_dev_password@localhost:5432/taskflow?sslmode=disable")
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil { log.Fatal(err) }
	var pool *pgxpool.Pool
	for i := 0; i < 30; i++ {
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			err = pool.Ping(ctx)
			if err == nil { break }
			pool.Close()
		}
		time.Sleep(time.Second)
	}
	if err != nil { log.Fatalf("connect postgres: %v", err) }
	defer pool.Close()
	_, err = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS tasks (
		id BIGSERIAL PRIMARY KEY, title TEXT NOT NULL,
		completed BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	if err != nil { log.Fatal(err) }

	rdb := redis.NewClient(&redis.Options{Addr: env("REDIS_ADDR", "localhost:6379")})
	s := &Server{db: pool, rdb: rdb}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /ready", s.ready)
	mux.HandleFunc("GET /api/tasks", s.tasks)
	mux.HandleFunc("POST /api/tasks", s.tasks)
	mux.HandleFunc("PATCH /api/tasks/", s.updateTask)
	mux.HandleFunc("DELETE /api/tasks/", s.deleteTask)

	handler := cors(mux)
	port := env("PORT", "8080")
	log.Printf("TaskFlow API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status":"ok"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second); defer cancel()
	if err := s.db.Ping(ctx); err != nil { http.Error(w, "postgres unavailable", 503); return }
	if err := s.rdb.Ping(ctx).Err(); err != nil { http.Error(w, "redis unavailable", 503); return }
	writeJSON(w, 200, map[string]string{"status":"ready"})
}
func (s *Server) tasks(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := s.db.Query(r.Context(), `SELECT id,title,completed,created_at FROM tasks ORDER BY id DESC`)
		if err != nil { http.Error(w, "database error", 500); return }
		defer rows.Close()
		out := []Task{}
		for rows.Next() {
			var t Task
			if err := rows.Scan(&t.ID,&t.Title,&t.Completed,&t.CreatedAt); err != nil { http.Error(w,"scan error",500); return }
			out = append(out,t)
		}
		writeJSON(w,200,out); return
	}
	if r.Method == http.MethodPost {
		var in struct { Title string `json:"title"` }
		if json.NewDecoder(r.Body).Decode(&in) != nil || strings.TrimSpace(in.Title)=="" { http.Error(w,"title is required",400); return }
		var t Task
		err := s.db.QueryRow(r.Context(), `INSERT INTO tasks(title) VALUES($1) RETURNING id,title,completed,created_at`, strings.TrimSpace(in.Title)).Scan(&t.ID,&t.Title,&t.Completed,&t.CreatedAt)
		if err != nil { http.Error(w,"create failed",500); return }
		writeJSON(w,201,t); return
	}
	http.Error(w,"method not allowed",405)
}
func (s *Server) updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r.URL.Path); if err != nil { http.Error(w,"invalid id",400); return }
	var in struct { Title *string `json:"title"`; Completed *bool `json:"completed"` }
	if json.NewDecoder(r.Body).Decode(&in) != nil { http.Error(w,"invalid JSON",400); return }
	var t Task
	err = s.db.QueryRow(r.Context(), `UPDATE tasks SET title=COALESCE($1,title), completed=COALESCE($2,completed) WHERE id=$3 RETURNING id,title,completed,created_at`, in.Title,in.Completed,id).Scan(&t.ID,&t.Title,&t.Completed,&t.CreatedAt)
	if errors.Is(err,pgx.ErrNoRows) { http.Error(w,"not found",404); return }; if err != nil { http.Error(w,"update failed",500); return }
	writeJSON(w,200,t)
}
func (s *Server) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r.URL.Path); if err != nil { http.Error(w,"invalid id",400); return }
	tag, err := s.db.Exec(r.Context(),`DELETE FROM tasks WHERE id=$1`,id)
	if err != nil { http.Error(w,"delete failed",500); return }; if tag.RowsAffected()==0 { http.Error(w,"not found",404); return }
	w.WriteHeader(http.StatusNoContent)
}
func pathID(p string) (int64,error) { v:=strings.Trim(strings.TrimPrefix(p,"/api/tasks/"),"/"); return strconv.ParseInt(v,10,64) }
func writeJSON(w http.ResponseWriter, status int, v any) { w.Header().Set("Content-Type","application/json"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(v) }
func env(k, fallback string) string { if v:=os.Getenv(k); v!="" { return v }; return fallback }
func cors(next http.Handler) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) { w.Header().Set("Access-Control-Allow-Origin","*"); w.Header().Set("Access-Control-Allow-Headers","Content-Type"); w.Header().Set("Access-Control-Allow-Methods","GET,POST,PATCH,DELETE,OPTIONS"); if r.Method=="OPTIONS" { w.WriteHeader(204); return }; next.ServeHTTP(w,r) }) }
