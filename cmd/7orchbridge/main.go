package main

import (
	"context"
	"encoding/json"
	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"os"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var result docker.Status
	var e error = docker.ErrInvalid
	if len(os.Args) == 5 && os.Args[1] == "recover-install" {
		result, e = docker.Local().Recover(ctx, os.Args[2], os.Args[3], os.Args[4])
	} else if len(os.Args) == 5 && os.Args[1] == "restart" {
		result, e = docker.Local().Restart(ctx, os.Args[2], os.Args[3], os.Args[4])
	} else if len(os.Args) == 4 {
		result, e = docker.Local().Action(ctx, os.Args[1], os.Args[2], os.Args[3])
	}
	if e != nil {
		json.NewEncoder(os.Stderr).Encode(map[string]any{"version": 1, "error": e.Error()})
		os.Exit(1)
	}
	json.NewEncoder(os.Stdout).Encode(result)
}
