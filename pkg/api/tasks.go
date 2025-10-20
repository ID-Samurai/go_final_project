package api

import (
	"go_final_project/pkg/db"
	"net/http"
	"strconv"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	limit := 50

	tasks, err := db.TasksFilter(limit, search)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	var result []map[string]string
	for _, task := range tasks {
		result = append(result, map[string]string{
			"id":      strconv.FormatInt(task.ID, 10),
			"date":    task.Date,
			"title":   task.Title,
			"comment": task.Comment,
			"repeat":  task.Repeat,
		})
	}

	if result == nil {
		result = make([]map[string]string, 0)
	}

	writeJSON(w, http.StatusOK, map[string]any{"tasks": result})
}
