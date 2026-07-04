package poller

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"websocketbasics/internals/models"
	"websocketbasics/internals/service"
)

type CryptoPoller struct {
	svc *service.CryptoService
}
func NewCryptoPoller(svc *service.CryptoService)*CryptoPoller{
	return &CryptoPoller{
		svc : svc,
	}
}
const api = "http://localhost:8080/prices"
func (h *CryptoPoller) FetchPrice(ctx context.Context){
	ping := time.NewTicker(1*time.Second)
	defer ping.Stop()
	for {
		select{
		case <-ping.C:
			h.decodeJSON(ctx)
		case <-ctx.Done():
			return
		}
	}
	 
}
func  (h *CryptoPoller) decodeJSON(ctx context.Context){
	 req , err := http.NewRequestWithContext(ctx,http.MethodGet,api,nil)
	 if err !=nil{
		slog.Error("New req cant create","error",err)
		return
	 }
	 resp , err := http.DefaultClient.Do(req)
	 if err !=nil{
		slog.Error("New req cant create","error",err)
		return
	 }
	 
    defer resp.Body.Close()
	var m []models.CryptoPrice
	if err := json.NewDecoder(resp.Body).Decode(&m); err !=nil{
		slog.Error("New req cant create","error",err)
		return
	}
	h.svc.StorePrice(m)

}