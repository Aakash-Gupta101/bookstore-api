package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

type timerWriter struct {
	gin.ResponseWriter
	start time.Time
}

func (w *timerWriter) WriteHeader(code int) {
	w.Header().Set("X-Response-Time", time.Since(w.start).String())
	w.ResponseWriter.WriteHeader(code)
}

func RequestTimer() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer = &timerWriter{ResponseWriter: c.Writer, start: time.Now()}
		c.Next()
	}
}
