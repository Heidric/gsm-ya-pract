package logger

import (
	"context"
	"net/http"
	"time"

	"GoldsteinSystemsMessenger/pkg/log"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var Log *zerolog.Logger

func Initialize(config *log.Config) (*log.Logger, error) {
	logger, err := log.NewLogger(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "new logger")
	}

	Log = logger.Zerolog()

	return logger, nil
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		if Log == nil {
			next.ServeHTTP(w, r)
			return
		}

		Log.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Msg("incoming request")

		next.ServeHTTP(w, r)

		Log.Info().
			Dur("latency", time.Since(start)).
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Msg("request done")
	})
}

type responseData struct {
	status int
	size   int
}

type loggingResponseWriter struct {
	http.ResponseWriter
	responseData *responseData
}

func (r *loggingResponseWriter) Write(b []byte) (int, error) {
	size, err := r.ResponseWriter.Write(b)
	r.responseData.size += size
	return size, err
}

func (r *loggingResponseWriter) WriteHeader(statusCode int) {
	r.ResponseWriter.WriteHeader(statusCode)
	r.responseData.status = statusCode
}
