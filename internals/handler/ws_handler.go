package handler

import (
	"context"

	"net/http"
	"websocketbasics/internals/hub"
	"websocketbasics/internals/service"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func NewRouter(ctx context.Context,r *chi.Mux,h *hub.Hub) {
	r.Get("/ws",func (w http.ResponseWriter,r *http.Request){
		conn, err :=websocket.Accept(w,r,nil)
		if err !=nil {

		}
		defer conn.CloseNow()
		service.Serve(ctx,uuid.New(),h,conn)
		
		
})
}