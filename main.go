package main

import "github.com/get-tony/ansible-query/cmd"

var Version = "dev"

func main() {
	cmd.Execute(Version)
}
