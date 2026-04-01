package server

import (
	"chat/pkg/log"
	"chat/pkg/protocol"
	"chat/pkg/common/constant"
	"chat/pkg/common/util"

	"google.golang.org/protobuf/proto"
	"github.com/google/uuid"

	"sync"
	"strings"
	"os"
	"encoding/base64"
)

var MyServer *Server

type Server struct {
	Clients map[string]*Client
	mutex   *sync.Mutex
	Broadcast chan []byte
	Register chan *Client
	Unregister chan *Client
}

func InitServer() *Server { 
	return &Server{
		mutex: &sync.Mutex{},
		Clients: make(map[string]*Client),
		Broadcast: make(chan []byte),
		Register: make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (s *Server) Start() {
	log.Logger.Info("start server", log.Any("start server", "start server..."))
	for {
		select {
			case client := <-s.Register:
				log.Logger.Info("register client", log.Any("register client", client))
				s.Clients[client.Name] = client
				msg := &protocol.Message{
					From:    "System",
					To:      client.Name,
					Content: "welcome!",
				}
				msgByte, _ := proto.Marshal(msg)
				client.Send <- msgByte
			case client := <-s.Unregister:
				log.Logger.Info("unregister client", log.Any("unregister client", client))
				if _, ok := s.Clients[client.Name]; ok {
					close(client.Send)
					delete(s.Clients, client.Name)
				}
			case message := <-s.Broadcast:
				log.Logger.Info("broadcast message", log.Any("broadcast message", string(message)))
				msg := &protocol.Message{}
				proto.Unmarshal(message, msg)
				if msg.To != "" {
					_,client := s.Clients[msg.From]
					if client {
						saveMessage(msg)
					}
				}
		}
	}
}

func (s *Server) saveMessage(message *protocol.Message) {
	switch message.ContentType {
	case constant.IMAGE:
		url := uuid.New().String() + ".png"
		index := strings.Index(message.Content, "base64")
		index += 7

		content := message.Content
		content = content[index:]

		dataBuffer, dataErr := base64.StdEncoding.DecodeString(content)
		if dataErr != nil {
			log.Logger.Error("transfer base64 to file error", log.String("transfer base64 to file error", dataErr.Error()))
			return
		}
		err := os.WriteFile(config.GetConfig().StaticPath.FilePath+url, dataBuffer, 0666)
		if err != nil {
			log.Logger.Error("write file error", log.String("write file error", err.Error()))
			return
		}
		message.Url = url
		message.Content = ""

	case constant.FILE:
		fileType := util.GetFileType
		nullStr := ""
		if nullStr == fileType {
			fileType = strings.ToLower(message.FileSuffix)
		}
		contentType := util.GetContentTypeBySuffix(fileType)
		url := uuid.New().String() + "." fileType
		err := os.WriteFile(config.GetConfig().StaticPath.FilePath+url, message.File, 0666)
		if err != nil {
			log.Logger.Error("write file error", log.String("write file error", err.Error()))
			return
		}
		message.Url = url
		message.File = nil
		message.ContentType = contentType
	}
	service.MessageService.SaveMessage(message)
}