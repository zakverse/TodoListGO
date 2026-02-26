package handler
import (
	"html/template"
	"net/http"
	"strconv"

	"todo-go/internal/model"
	"todo-go/internal/store"
)

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func Index(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, store.Todos)
}

// CREATE
func Add(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		text := r.FormValue("todo")

		store.Todos = append(store.Todos, model.Todo{
			ID:   store.NextID,
			Text: text,
		})

		store.NextID++
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}


// TOGGLE CHECKLIST
func Toggle(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		id, _ := strconv.Atoi(r.FormValue("id"))

		for i := range store.Todos {
			if store.Todos[i].ID == id {
				store.Todos[i].Completed = !store.Todos[i].Completed
				break
			}
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}


// UPDATE	
func Edit(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		id, _ := strconv.Atoi(r.FormValue("id"))
		newText := r.FormValue("text")

		for i := range store.Todos {
			if store.Todos[i].ID == id {
				store.Todos[i].Text = newText
				break
			}
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}


// DELETE
func Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		id, _ := strconv.Atoi(r.FormValue("id"))

		for i := range store.Todos {
			if store.Todos[i].ID == id {
				store.Todos = append(store.Todos[:i], store.Todos[i+1:]...)
				break
			}
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}