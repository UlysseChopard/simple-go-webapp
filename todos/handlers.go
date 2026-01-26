package todos

import (
	"net/http"
	"strconv"
	"text/template"

	"github.com/UlysseChopard/simple-go-webapp/server"
	"github.com/cvilsmeier/sqinn-go/v2"
)

func index(_ *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		tmpl, err := template.ParseFiles("index.html")
		if err != nil {
			http.Error(w, "Unable to load index.html", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	}
}

func get(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		var todos []Todo
		for _, values := range s.Db.MustQueryRows("SELECT id, title, completed FROM todos", nil, []byte{sqinn.ValInt32, sqinn.ValString, sqinn.ValInt32}) {
			todos = append(todos,
				Todo{
					ID:        values[0].Int32,
					Title:     values[1].String,
					Completed: values[2].Int32 != 0,
				})
		}
		var html string
		for _, todo := range todos {
			html += todo.renderHTML()
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	}
}

func create(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
		title := r.FormValue("title")
		if title == "" {
			http.Error(w, "Title is required", http.StatusBadRequest)
			return
		}
		t := sqinn.StringValue(title)
		s.Db.MustExecParams("INSERT INTO todos (title, completed) VALUES (?, 0)", 1, 1, []sqinn.Value{t})
		rows := s.Db.MustQueryRows("SELECT id FROM todos WHERE title = ?", []sqinn.Value{t}, []byte{sqinn.ValInt32})
		if len(rows) > 1 {
			http.Error(w, "Many rows match this ID", http.StatusInternalServerError)
			return
		}
		if len(rows) == 0 {
			http.Error(w, "ID not found", http.StatusNotFound)
			return
		}
		todo := Todo{
			ID:        rows[0][0].Int32,
			Title:     title,
			Completed: false,
		}

		html := todo.renderHTML()
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	}
}

func setCompleted(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := r.PathValue("todo")
		if t == "" {
			http.Error(w, "Todo ID is required", http.StatusBadRequest)
			return
		}
		id, err := strconv.Atoi(t)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Unable to parse form data", http.StatusBadRequest)
			return
		}
		i := sqinn.Int32Value(id)
		rows := s.Db.MustQueryRows("SELECT title FROM todos WHERE id = ?", []sqinn.Value{i}, []byte{sqinn.ValString})
		if len(rows) > 1 {
			http.Error(w, "Many rows match this ID", http.StatusInternalServerError)
			return
		}
		if len(rows) == 0 {
			http.Error(w, "ID not found", http.StatusNotFound)
			return
		}
		completed := r.FormValue("completed")
		c, err := strconv.ParseBool(completed)
		var update int
		if c {
			update = 0
		} else {
			update = 1
		}
		todo := Todo{
			ID:        id,
			Title:     rows[0][0].String,
			Completed: c,
		}
		s.Db.MustExecParams("UPDATE todos SET completed = ? WHERE id = ?", 1, 2, []sqinn.Value{sqinn.Int32Value(update), i})
		html := todo.renderHTML()
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	}
}

func remove(s *server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		todo := r.PathValue("todo")
		if todo == "" {
			http.Error(w, "Todo ID is required", http.StatusBadRequest)
			return
		}
		id, err := strconv.Atoi(todo)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		s.Db.MustExecParams("DELETE FROM todos WHERE id = ?", 1, 1, []sqinn.Value{sqinn.Int32Value(id)})
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(""))
	}
}
