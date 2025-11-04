package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "grpc-go/todo"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to the gRPC server
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewTodoServiceClient(conn)

	// Add some todos
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	todos := []string{"Learn Go", "Build gRPC app", "Contribute to open source"}

	for _, title := range todos {
		res, err := client.AddTodo(ctx, &pb.TodoRequest{Title: title})
		if err != nil {
			log.Fatalf("⚠️ Could not add todo: %v", err)
		}
		fmt.Println("✅", res.Message)
	}

	// List all todos
	listRes, err := client.ListTodos(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("⚠️ Could not list todos: %v", err)
	}

	fmt.Println("\n📋 Todo List:")
	for _, todo := range listRes.Todos {
		fmt.Printf("- %s (done: %v)\n", todo.Title, todo.Completed)
	}
}
