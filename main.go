package main

import (
	"os"

)

func main(){

	args := os.Args

	code := Run(args[1:])

	os.Exit(code)

}