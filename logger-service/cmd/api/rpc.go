package main

import (
	"fmt"
	"logger/data"
	"net"
	"net/rpc"

	"go.mongodb.org/mongo-driver/mongo"
)

type RPCPayload struct {
	Name string
	Data string
}

type RPCServer struct {
	insert func(data.LogEntry) error
}

func (server *RPCServer) LogInfo(payload RPCPayload, response *string) error {
	entry := data.LogEntry{Name: payload.Name, Data: payload.Data}
	if err := server.insert(entry); err != nil {
		return err
	}
	*response = "Processed payload via RPC:" + payload.Name
	return nil
}

func startRPC(client *mongo.Client) error {
	server := rpc.NewServer()
	if err := server.Register(&RPCServer{insert: func(entry data.LogEntry) error {
		return entry.Insert(client)
	}}); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", ":5001")
	if err != nil {
		return fmt.Errorf("listen for RPC: %w", err)
	}
	go server.Accept(listener)
	return nil
}
