package post

import (
	"PostsApp/internal/application/post"
	"encoding/json"
	"net/http"
	"strconv"
)

type Handler struct {
	getPost *post.GetPostUseCase
}

func NewHandler(
	getPost *post.GetPostUseCase,
) *Handler {
	return &Handler{
		getPost: getPost,
	}
}

func (h *Handler) GetPost(writer http.ResponseWriter, request *http.Request) {
	rawId := request.PathValue("id")
	id, err := strconv.ParseInt(rawId, 10, 64)
	if err != nil {
		http.Error(writer, "Invalid post ID", http.StatusBadRequest)
		return
	}

	result, err := h.getPost.Execute(request.Context(), id)
	if err != nil {
		http.Error(writer, "Post not found", http.StatusNotFound)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	for err := json.NewEncoder(writer).Encode(result); err != nil; {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
	}
}
