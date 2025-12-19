package handlers

import (
	"net/http"

	"github.com/nasrul21/stnemetats-knab/lib/httprouter"
	"github.com/nasrul21/stnemetats-knab/lib/response"
)

type StatementHttpHandler struct {
	router *httprouter.HTTPRouter
}

func NewStatementHttpHandler(router *httprouter.HTTPRouter) *StatementHttpHandler {
	return &StatementHttpHandler{
		router: router,
	}
}

func (h *StatementHttpHandler) InitializeRoutes() {
	h.router.POST("/statements", h.UploadStatements)
	h.router.GET("/balance", h.GetBalance)
	h.router.GET("/transactions/issues", h.GetTransactionsIssues)
}

func (h *StatementHttpHandler) UploadStatements(r *http.Request) (statusCode int, data response.BaseResponse) {
	uploadID := 1
	return 200, response.BaseResponse{
		Data: map[string]interface{}{
			"upload_id": uploadID,
		},
	}
}

func (h *StatementHttpHandler) GetBalance(r *http.Request) (statusCode int, data response.BaseResponse) {
	return 200, response.BaseResponse{
		Data: map[string]interface{}{
			"total_balance": 111000,
		},
	}
}

func (h *StatementHttpHandler) GetTransactionsIssues(r *http.Request) (statusCode int, data response.BaseResponse) {
	return 200, response.BaseResponse{
		Data: map[string]interface{}{
			"data": []string{
				"transactrion_1", "transaction_2", "transaction_3",
			},
		},
	}
}
