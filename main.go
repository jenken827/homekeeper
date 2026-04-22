package main

import (
	"jenken827.com/jenken827/project-name/bootstrap"
	"jenken827.com/jenken827/project-name/globals"
	"jenken827.com/jenken827/project-name/server"
)

func main() {
	globals.Parse()
	bootstrap.Init()
	server.Run()
}
