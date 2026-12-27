package main

import (
	"fmt"
	businescore "mainstudy/busines_core"
	"mainstudy/netcore"
)

func main() {
	company := businescore.NewCompany()
	HTTPHandler := netcore.NewHTTPHandlers(company)
	HTTPServer := netcore.NewHTTPServer(HTTPHandler)
	if err := HTTPServer.StartServer(); err != nil {
		fmt.Println("Server No Connect")
	}
}
