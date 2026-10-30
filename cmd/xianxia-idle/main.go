package main

import (
	"flag"
	"log"
	"net/http"
	"strconv"
	"time"

	"xianxia-idle/internal/game"
	"xianxia-idle/internal/server"
)

func main() {
	port := flag.Int("port", 8080, "local HTTP port")
	data := flag.String("data", "data/state.json", "save file path")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}
	store, err := game.Open(*data, time.Now)
	if err != nil {
		log.Fatal(err)
	}
	address := "127.0.0.1:" + strconv.Itoa(*port)
	log.Printf("仙途已启动：http://%s", address)
	server := &http.Server{Addr: address, Handler: server.New(store, "web"), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
