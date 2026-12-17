package main

import (
	"context"
	"fmt"
	"logger/data"
	"logger/logs"
	"net"

	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc"
)

type LogServer struct {
	logs.UnimplementedLogServiceServer
	client *mongo.Client
}

func (server *LogServer) WriteLog(_ context.Context, request *logs.LogRequest) (*logs.LogResponse, error) {
	entry := data.LogEntry{Name: request.GetLogEntry().GetName(), Data: request.GetLogEntry().GetData()}
	if err := entry.Insert(server.client); err != nil {
		return nil, err
	}
	return &logs.LogResponse{Result: "logged via gRPC"}, nil
}

func startGRPC(client *mongo.Client) error {
	listener, err := net.Listen("tcp", ":50001")
	if err != nil {
		return fmt.Errorf("listen for gRPC: %w", err)
	}
	server := grpc.NewServer()
	logs.RegisterLogServiceServer(server, &LogServer{client: client})
	go server.Serve(listener)
	return nil
}
