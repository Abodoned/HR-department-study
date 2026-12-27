package main

import (
	"context"
	"fmt"
	"mainstudy/database"
	"mainstudy/netcore"
	"os"
)

func main() {
	conn := os.Getenv("CONN_STRING")
	Pool, err := database.NewPool(context.Background(), conn)
	if err != nil {
		fmt.Println("Failed to create pool:", err)
		return
	}
	data := database.NewCompanyDAO(Pool)
	HTTPHandler := netcore.NewHTTPHandlers(data, context.Background())
	HTTPServer := netcore.NewHTTPServer(HTTPHandler)
	if err := HTTPServer.StartServer(); err != nil {
		fmt.Println("Server No Connect")
	}
}
