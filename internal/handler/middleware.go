package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

// timerWriter sets X-Response-Time just before the headers are sent.
// Setting a header after c.Next() is too late: by then the handler has already
// written the body, and net/http ignores later header changes.
type timerWriter struct {
	gin.ResponseWriter
	start time.Time
}

func (w *timerWriter) WriteHeaderNow() {
	if !w.Written() {
		w.Header().Set("X-Response-Time", time.Since(w.start).String())
	}
	w.ResponseWriter.WriteHeaderNow()
}

func (w *timerWriter) Write(p []byte) (int, error) {
	w.WriteHeaderNow()
	return w.ResponseWriter.Write(p)
}

func (w *timerWriter) WriteString(s string) (int, error) {
	w.WriteHeaderNow()
	return w.ResponseWriter.WriteString(s)
}

// RequestTimer reports how long the request took in X-Response-Time.
func RequestTimer() gin.HandlerFunc {
	return func(c *gin.Context) {
		tw := &timerWriter{ResponseWriter: c.Writer, start: time.Now()}
		c.Writer = tw
		c.Next()
		// Covers responses with no body (e.g. 204), which never call Write.
		tw.WriteHeaderNow()
	}
}
