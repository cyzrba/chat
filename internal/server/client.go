package server

import (
	"chat/pkg/log"
	"chat/pkg/protocol"
	"chat/pkg/common/constant"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

type Client struct {
	Conn *websocket.Conn
	Name string
	Send chan []byte
}

func (c *Client) Read() {
	defer func ()  {
		MyServer.Unregister <- c
		c.Conn.Close()
	}()

	for {
		c.Conn.PongHandler()
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			log.Logger.Error("client read message error", log.Any("client read message error", err.Error()))
			MyServer.Unregister <- c
			c.Conn.Close()
			break
		}
		msg := &protocol.Message{}
		proto.Unmarshal(message, msg)

		if msg.Type == constant.HEAT_BEAT {
			pong := &protocol.Message{
				Content: constant.PONG,
				Type:    constant.HEAT_BEAT,
			}
			pongByte,err := proto.Marshal(pong)
			if err != nil {
				log.Logger.Error("client write message error", log.Any("client write message error", err.Error()))
			}
			c.Conn.WriteMessage(websocket.TextMessage, pongByte)
		} else { 
			MyServer.Broadcast <- message
		}
	}
}

func (c *Client) Write() {
	defer func ()  {
		c.Conn.Close()
	}()
	for message := range c.Send {
		c.Conn.WriteMessage(websocket.TextMessage, message)
	}
}