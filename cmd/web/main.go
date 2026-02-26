package main
import(
	"net/http"
	"todo-go/internal/handler"
)

func main() {
	http.HandleFunc("/", handler.Index)
	http.HandleFunc("/add", handler.Add)
	http.HandleFunc("/edit", handler.Edit)
	http.HandleFunc("/delete", handler.Delete)
	http.HandleFunc("/toggle", handler.Toggle)

	//CSS
	http.Handle("/static/",
		http.StripPrefix("/static/",
			http.FileServer(http.Dir("./static")),
		),
	)

	http.ListenAndServe(":8080", nil)
}