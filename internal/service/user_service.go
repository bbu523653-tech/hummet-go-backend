package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"my-go-project/internal/service"
	"my-go-project/pkg/utils"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RespondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	users := service.GetAllUsers()
	utils.RespondJSON(w, users, http.StatusOK)
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RespondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		utils.RespondError(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[3])
	if err != nil {
		utils.RespondError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user := service.GetUserByID(id)
	if user == nil {
		utils.RespondError(w, "User not found", http.StatusNotFound)
		return
	}

	utils.RespondJSON(w, user, http.StatusOK)
}
