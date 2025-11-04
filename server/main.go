package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "grpc-go/todo" // import your generated protobuf package

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedTodoServiceServer
	todos []string
}

// AddTodo adds a new todo item
func (s *server) AddTodo(ctx context.Context, req *pb.TodoRequest) (*pb.TodoResponse, error) {
	s.todos = append(s.todos, req.Title)
	msg := fmt.Sprintf("Added todo: %s", req.Title)
	log.Println(msg)
	return &pb.TodoResponse{Message: msg}, nil
}

// ListTodos lists all todo items
func (s *server) ListTodos(ctx context.Context, req *pb.Empty) (*pb.TodoList, error) {
	var todoList []*pb.Todo
	for _, title := range s.todos {
		todoList = append(todoList, &pb.Todo{Title: title, Completed: false})
	}
	return &pb.TodoList{Todos: todoList}, nil
}

func main() {
	// Create a TCP listener
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create a new gRPC server
	s := grpc.NewServer()
	pb.RegisterTodoServiceServer(s, &server{})

	log.Println("🚀 gRPC Todo server running on port :50051...")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
