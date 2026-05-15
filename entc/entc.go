package main

import (
	"log"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

func main() {
	err := entc.Generate("./ent/schema", &gen.Config{
		Target: "./ent",
	})
	if err != nil {
		log.Fatalf("running ent codegen: %v", err)
	}
}
