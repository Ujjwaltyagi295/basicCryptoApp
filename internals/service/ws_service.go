package service

import (
	"context"
	"sync"
	"time"
	"websocketbasics/internals/hub"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

type message struct {
}
type Client struct {
	id     uuid.UUID
	userId uuid.UUID
	hub    *hub.Hub
	send   chan []byte
	wg     sync.WaitGroup
	conn   *websocket.Conn
	cancel  context.CancelFunc
	once sync.Once
}

var _ hub.Client = (*Client)(nil)
func (c *Client) shutdown(){c.once.Do(c.cancel)}
func (c *Client) SendData(data []byte) {
	select{
	case c.send<-data:
		return
	default: 
		c.shutdown()
		return
	}
	
 }
func  Serve(serverCtx context.Context, userId uuid.UUID, h *hub.Hub, conn *websocket.Conn) {
		ctx , cancel:= context.WithCancel(serverCtx)
		defer cancel()
	c := &Client{
		id:     uuid.New(),
		userId: userId,
		send:   make(chan []byte,256),
		hub:    h,
		conn:   conn,
		cancel: cancel,
	}
	
	defer func() {
		c.hub.Unregister(c.id)
		c.conn.CloseNow()
	}()
	c.hub.Register(c, c.id)
	
	c.wg.Add(1)
	go func(){
		defer c.wg.Done()
		c.WriteLoop(ctx)
	}()
	c.ReadLoop(ctx)
	c.wg.Wait()


}
func (c *Client) ReadLoop(ctx context.Context){
	for {
		 _,_,err := c.conn.Read(ctx)
		 if err !=nil{
			return
		 }
	}
}

func (c *Client) WriteLoop(ctx context.Context) {
	ping := time.NewTicker(time.Second*10)
	defer ping.Stop()
	
	for {
		select {
		case val, ok := <-c.send:
			if !ok {
				return
			}
			wctx, cancel := context.WithTimeout(ctx, time.Second*10)
			
			err := c.conn.Write(wctx, websocket.MessageText, val)
			cancel()
			if err !=nil{
				return
			}
		case <-ping.C:
				pctx, cancel := context.WithTimeout(ctx, time.Second*10)
				err := c.conn.Ping(pctx)
				cancel()
				if err !=nil{
					return
				}
		
		case <-ctx.Done():
			return	
		}
	}
}
