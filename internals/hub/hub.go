package hub

import (
	"fmt"
	"sync"

	"github.com/google/uuid"
)

type Client interface {
	SendData([]byte)
}
type Hub struct {
	client map[uuid.UUID]Client
	mu     sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		client: make(map[uuid.UUID]Client),
	}
}
func (h *Hub) Register(c Client, id uuid.UUID) {
	defer h.mu.Unlock()
	h.mu.Lock()
	h.client[id] = c
	fmt.Println("new user registering")

}
func (h *Hub) Unregister(id uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.client, id)

}
func (h *Hub) Send(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, c := range h.client {
		c.SendData(msg)
	}

}
