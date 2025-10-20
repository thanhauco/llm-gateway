package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func WatchConfig(path string, fn func()) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGHUP)
	
	go func() {
		for range sigs {
			log.Println("Reloading config...")
			fn()
		}
	}()
}
