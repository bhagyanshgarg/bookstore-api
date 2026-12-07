package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// timingWriter adds X-Response-Time just before the headers go out. Setting a
// header after c.Next() would be too late: the first write already sent them.
type timingWriter struct {
	gin.ResponseWriter
	start time.Time
}

func (w *timingWriter) stamp() {
	if !w.Written() {
		w.Header().Set("X-Response-Time", strconv.FormatInt(time.Since(w.start).Microseconds(), 10)+"µs")
	}
}

func (w *timingWriter) WriteHeaderNow() {
	w.stamp()
	w.ResponseWriter.WriteHeaderNow()
}

func (w *timingWriter) Write(b []byte) (int, error) {
	w.stamp()
	return w.ResponseWriter.Write(b)
}

func (w *timingWriter) WriteString(s string) (int, error) {
	w.stamp()
	return w.ResponseWriter.WriteString(s)
}

// RequestTimer reports how long the handler chain took in the X-Response-Time header.
func RequestTimer() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer = &timingWriter{ResponseWriter: c.Writer, start: time.Now()}
		c.Next()
	}
}
