package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Todo 對象：表示一個待辦事項。
// Intent: 明確列出 todo 的欄位與 JSON 序列化欄位名稱，讓前端／API 使用者能夠一致讀寫。
type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

// Store 是一個簡單的記憶體資料存取層，並支援檔案（JSON）持久化。
// Intent: 把資料操作（CRUD）集中在 Store，用 mutex 保護，維持 API handler 的簡潔性。
type Store struct {
	mu    sync.Mutex
	todos map[int]Todo
	next  int
	file  string
}

// NewStore 建立一個 Store 實例，若提供 filePath，會嘗試讀取該 JSON 檔來還原資料。
// Intent: 支援簡單的檔案持久化以便開發/測試，但對於生產請使用 DB。
func NewStore(filePath string) (*Store, error) {
	s := &Store{
		todos: make(map[int]Todo),
		next:  1,
		file:  filePath,
	}
	if filePath == "" {
		return s, nil
	}
	// 確保父目錄存在，否則讀檔/寫檔會失敗
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return nil, err
	}
	f, err := os.Open(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// 檔案不存在視為空 store
			return s, nil
		}
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	var list []Todo
	if len(data) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	for _, t := range list {
		s.todos[t.ID] = t
		if t.ID >= s.next {
			s.next = t.ID + 1
		}
	}
	return s, nil
}

// saveLocked 底層儲存方法，呼叫者需在外層鎖定 mutex（本程式統一在持有鎖的情況下呼叫）
func (s *Store) saveLocked() error {
	if s.file == "" {
		return nil
	}
	list := make([]Todo, 0, len(s.todos))
	for _, t := range s.todos {
		list = append(list, t)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.file)
}

// Create: 建立一筆新 todo
// Intent: 在同一個臨界區域內分配 ID 並插入 map，避免 race condition
func (s *Store) Create(title string) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Todo{
		ID:        s.next,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now().UTC(),
	}
	s.todos[t.ID] = t
	s.next++
	if err := s.saveLocked(); err != nil {
		return Todo{}, err
	}
	return t, nil
}

// GetAll: 取得所有 todos 的切片快照
// Intent: 回傳資料的快照避免外部直接修改內部 map
func (s *Store) GetAll() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]Todo, 0, len(s.todos))
	for _, t := range s.todos {
		list = append(list, t)
	}
	return list
}

// Get: 取得單筆 todo
func (s *Store) Get(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.todos[id]
	return t, ok
}

// Update: 更新 todo
// Intent: title 為空字串代表不更新 title；completed 為 nil 代表不更新完成狀態
func (s *Store) Update(id int, title string, completed *bool) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.todos[id]
	if !ok {
		return Todo{}, fmt.Errorf("not found")
	}
	if title != "" {
		t.Title = title
	}
	if completed != nil {
		t.Completed = *completed
	}
	s.todos[id] = t
	if err := s.saveLocked(); err != nil {
		return Todo{}, err
	}
	return t, nil
}

// Delete: 刪除 todo
func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.todos[id]; !ok {
		return fmt.Errorf("not found")
	}
	delete(s.todos, id)
	return s.saveLocked()
}

// 全域 store（方便範例使用）
var store *Store

// writeJSON: 統一 JSON 回應格式
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// todosHandler: 處理 /todos 的 GET（列表）與 POST（建立）
func todosHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list := store.GetAll()
		writeJSON(w, http.StatusOK, list)
		return
	case http.MethodPost:
		var in struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		if strings.TrimSpace(in.Title) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title required"})
			return
		}
		t, err := store.Create(in.Title)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, t)
		return
	default:
		w.Header().Set("Allow", "GET, POST")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
}

// todoHandler: 處理 /todos/{id} 的 GET/PUT/PATCH/DELETE
func todoHandler(w http.ResponseWriter, r *http.Request) {
	// 預期路徑格式：/todos/{id}
	idStr := strings.TrimPrefix(r.URL.Path, "/todos/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		t, ok := store.Get(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, t)
		return
	case http.MethodPut, http.MethodPatch:
		var in struct {
			Title     *string `json:"title"`
			Completed *bool   `json:"completed"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		title := ""
		if in.Title != nil {
			title = *in.Title
		}
		t, err := store.Update(id, title, in.Completed)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, t)
		return
	case http.MethodDelete:
		if err := store.Delete(id); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	default:
		w.Header().Set("Allow", "GET, PUT, PATCH, DELETE")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
}

func main() {
	var err error
	dataFile := filepath.Join("./", "todos.json")
	store, err = NewStore(dataFile)
	if err != nil {
		log.Fatalf("failed to create store: %v", err)
	}

	http.HandleFunc("/todos", todosHandler)
	http.HandleFunc("/todos/", todoHandler)

	addr := ":8080"
	fmt.Printf("Starting todo API server at http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
