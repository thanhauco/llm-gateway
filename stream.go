package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func StreamHandler(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")

	w := c.Writer
	flusher, _ := w.(http.Flusher)

	for i := 0; i < 10; i++ {
		fmt.Fprintf(w, "data: chunk %d\n\n", i)
		flusher.Flush()
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
}
