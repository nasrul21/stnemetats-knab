package main

import (
	"fmt"
	"net/http"

	"github.com/nasrul21/stnemetats-knab/internal/handlers"
	"github.com/nasrul21/stnemetats-knab/lib/eventbus"
	"github.com/nasrul21/stnemetats-knab/lib/httprouter"
	"github.com/nasrul21/stnemetats-knab/lib/response"
)

func main() {
	router := httprouter.NewRouter()

	statementHttpHandler := handlers.NewStatementHttpHandler(router)
	statementHttpHandler.InitializeRoutes()

	router.GET("/hello", func(r *http.Request) (statusCode int, data response.BaseResponse) {
		return 200, response.BaseResponse{
			Data: map[string]interface{}{
				"Hello": "World",
			},
		}
	})

	bus := eventbus.NewEventBus()

	ch1 := bus.Subscribe(("event:test"))
	go func() {
		for msg := range ch1 {
			fmt.Println("Handler 1 received:", msg)
		}
	}()

	// Publisher
	bus.Publish("event:test", "Upload ID: 123")
	bus.Publish("event:test", "Upload ID: 456")

	fmt.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		fmt.Println(err)
	}
}
