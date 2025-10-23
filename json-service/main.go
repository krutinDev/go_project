package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// ErrorResponse — стандартная форма JSON-ошибки.
// Поле Details опционально, появляется только при наличии (omitempty).
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// HealthResponse — ответ для /healthz.
type HealthResponse struct {
	Status string    `json:"status"`
	Time   time.Time `json:"time"`
}

// EchoResponse — пример полезной нагрузки для /api/v1/echo.
type EchoResponse struct {
	Message string `json:"message"`
	Length  int    `json:"length"`
	// Пример: возьмем необязательный параметр "times" и продублируем сообщение N раз
	Repeated string `json:"repeated,omitempty"`
}

// writeJSON пишет объект v как JSON в ответ с указанным статусом.
// Возвращает ошибку, если кодирование или запись не удались.
// Важно: если writeJSON вернет ошибку, мы не сможем безопасно "дописать" ещё что-то в ответ,
// поэтому такие ошибки обычно только логируются.
func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	enc := json.NewEncoder(w)
	// Для читаемости укажем отступы. В проде можно убрать для экономии трафика.
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// parseTimes — разбирает необязательный query-параметр "times" (целое число 1..20).
// Возвращает значение по умолчанию 1, если параметр не задан.
// Если значение некорректно — вернет осмысленную ошибку.
func parseTimes(r *http.Request) (int, error) {
	q := r.URL.Query().Get("times")
	if q == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(q)
	if err != nil {
		return 0, fmt.Errorf("parameter 'times' must be an integer: %w", err)
	}
	if n < 1 || n > 20 {
		return 0, errors.New("parameter 'times' must be between 1 and 20")
	}
	return n, nil
}

// echoHandler — обработчик GET /api/v1/echo?name=...
// Демонстрирует валидацию входных данных и возврат JSON ошибок.
func echoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		// 405 Method Not Allowed
		w.Header().Set("Allow", http.MethodGet)
		_ = writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error:   "method_not_allowed",
			Details: "Use HTTP GET for this endpoint",
		})
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		// 400 Bad Request — отсутствует обязательный параметр.
		_ = writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Details: "Query parameter 'name' is required, e.g. /api/v1/echo?name=Alice",
		})
		return
	}

	times, err := parseTimes(r)
	if err != nil {
		// 400 Bad Request — неверный формат или диапазон.
		_ = writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Details: err.Error(),
		})
		return
	}

	msg := fmt.Sprintf("Hello, %s!", name)

	var repeated string
	for i := 0; i < times; i++ {
		repeated += msg
		if i < times-1 {
			repeated += " "
		}
	}

	resp := EchoResponse{
		Message:  msg,
		Length:   len(name),
		Repeated: repeated,
	}

	if err := writeJSON(w, http.StatusOK, resp); err != nil {
		// Ошибка кодирования/записи ответа — логируем.
		log.Printf("writeJSON error: %v", err)
	}
}

// healthHandler — простой healthcheck.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		_ = writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error:   "method_not_allowed",
			Details: "Use HTTP GET for this endpoint",
		})
		return
	}

	resp := HealthResponse{
		Status: "ok",
		Time:   time.Now().UTC(),
	}
	if err := writeJSON(w, http.StatusOK, resp); err != nil {
		log.Printf("writeJSON error: %v", err)
	}
}

// notFoundJSON — универсальный ответ 404 в JSON.
func notFoundJSON(w http.ResponseWriter, r *http.Request) {
	_ = writeJSON(w, http.StatusNotFound, ErrorResponse{
		Error:   "not_found",
		Details: "The requested resource was not found",
	})
}

// loggingMiddleware — простой логгер входящих запросов.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// В реальном сервисе можно логировать client IP, user-agent и т.п.
		log.Printf("%s %s", r.Method, r.URL.String())
		next.ServeHTTP(w, r)
		log.Printf("done in %s", time.Since(start))
	})
}

func main() {
	// Порт можно задать через переменную окружения PORT, по умолчанию 8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/api/v1/echo", echoHandler)
	// Обработчик по умолчанию — 404 JSON:
	mux.HandleFunc("/", notFoundJSON)

	// Обернем mux в middleware для логирования.
	handler := loggingMiddleware(mux)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: handler,
		// Небольшие таймауты для безопасности/стабильности:
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Грейсфул-шатдаун: по Ctrl+C или SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Асинхронно запускаем сервер.
	go func() {
		log.Printf("listening on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// Любая ошибка, кроме штатного закрытия — фатальная.
			log.Fatalf("ListenAndServe error: %v", err)
		}
	}()

	// Ждем сигнал завершения.
	<-ctx.Done()
	log.Println("shutdown signal received")

	// Даём до 5 секунд на корректное завершение активных запросов.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	} else {
		log.Println("server stopped gracefully")
	}
}
