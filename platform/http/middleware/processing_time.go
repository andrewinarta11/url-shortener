package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type timingWriter struct {
	gin.ResponseWriter
	start time.Time
}

func (w *timingWriter) WriteHeaderNow() {
	if !w.Written() {
		elapsed := time.Since(w.start).Microseconds()

		w.Header().Set(
			"X-Processing-Time-Micros",
			strconv.FormatInt(elapsed, 10),
		)
	}

	w.ResponseWriter.WriteHeaderNow()
}

func (w *timingWriter) Write(data []byte) (int, error) {
	w.WriteHeaderNow()
	return w.ResponseWriter.Write(data)
}

func (w *timingWriter) WriteString(data string) (int, error) {
	w.WriteHeaderNow()
	return w.ResponseWriter.WriteString(data)
}

func (w *timingWriter) Flush() {
	w.WriteHeaderNow()
	w.ResponseWriter.Flush()
}

func ProcessingTime() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		original := c.Writer
		c.Writer = &timingWriter{
			ResponseWriter: original,
			start:          start,
		}

		c.Next()

		if !c.Writer.Written() {
			c.Writer.WriteHeaderNow()
		}

		c.Writer = original
	}
}

// Keep this assertion to ensure the wrapper implements Gin's interface.
var _ gin.ResponseWriter = (*timingWriter)(nil)

// Ensure the underlying HTTP response writer contract is available.
var _ http.ResponseWriter = (*timingWriter)(nil)
