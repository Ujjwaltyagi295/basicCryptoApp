package service

import (
	"encoding/json"
	"log/slog"
	"websocketbasics/internals/hub"
	"websocketbasics/internals/models"
)

type CryptoService struct {
	data map[string]models.CryptoPrice
	hub  *hub.Hub
}

func NewCryptoService(h *hub.Hub) *CryptoService {
	return &CryptoService{
		data: make(map[string]models.CryptoPrice, 3),
		hub:  h,
	}
}

func (c *CryptoService) StorePrice(data []models.CryptoPrice) {
	var changed bool
	for _, d := range data {
		symb, exists := c.data[d.Symbol]
		if !exists {
			c.data[d.Symbol] = d
			continue
		}
		if symb.Price == d.Price {
			continue
		}
		c.data[d.Symbol] = d
		changed=true
	}
	
	jsonData, err := json.Marshal(c.data)
	if err != nil {
		slog.Error("failed to marshal crypto data", "error", err)
		return
	}
if changed{
	
	c.hub.Send(jsonData)
}

}
