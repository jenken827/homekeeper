package main

import (
	"jenken827.com/jenken827/money-tracker/bootstrap"
	"jenken827.com/jenken827/money-tracker/globals"
	"jenken827.com/jenken827/money-tracker/server"
)

func main() {
	globals.Parse()
	bootstrap.Init()
	server.Run()
}
