package handler

import (
	"net/http"

	"{{MODULE_PATH}}/internal/usecase"
	"github.com/gin-gonic/gin"
)

type ExampleHandler struct {
	useCase *usecase.ExampleUseCase
}

func NewExampleHandler(useCase *usecase.ExampleUseCase) *ExampleHandler {
	return &ExampleHandler{useCase: useCase}
}

func (h *ExampleHandler) Health(c *gin.Context) {
	resp, err := h.useCase.Health(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, resp)
}
