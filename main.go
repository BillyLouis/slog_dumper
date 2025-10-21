package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	message string
)

func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex

	//-- Start the HTTP server in a separate goroutine
	fmt.Println("--- Starting Logger Dumper ---")
	go func() {
		http.HandleFunc("/", handlerWithMsg(&message, &mu))
		http.ListenAndServe(":8080", nil)
	}()

	//-- Add wait group for the streamer goroutine
	wg.Add(1)

	//-- Start the streamer goroutine
	go streamer(&wg, &mu)

	//-- Update the message periodically in the main function
	for i := 0; i < 10; i++ {
		i_int2string := fmt.Sprintf("%d", i)
		newMessage := "Main update: Hello, World! " + i_int2string

		mu.Lock()
		message = newMessage
		mu.Unlock()

		time.Sleep(2 * time.Second)

		//-- Log the new message even if no requests are being received
		logger := createLogger()
		logger.Info("Main log update",
			"message", newMessage,
		)
	}

	wg.Wait()
	fmt.Println("\nEnd Of Program !")
}

// -- Create a logger with a file handler
func createLogger() *slog.Logger {
	file, err := os.OpenFile("logfile.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	handler := slog.NewTextHandler(file, nil)
	logger := slog.New(handler)
	return logger
}

// -- Function to log the GET request
func logRequest(logger *slog.Logger, r *http.Request, msg string) {
	logger.Info("Received GET request",
		slog.Group("request",
			"method", r.Method,
			"url", r.URL.String(),
		),
		"message", msg,
	)
}

// -- Handler function with dynamic message
func handlerWithMsg(msg *string, mu *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger := createLogger()

		mu.Lock()
		currentMessage := *msg
		mu.Unlock()

		logRequest(logger, r, currentMessage)
		w.Write([]byte(currentMessage))
	}
}

// -- Streamer function to update the message
func streamer(wg *sync.WaitGroup, mu *sync.Mutex) {
	defer wg.Done()

	for i := 0; i < 10; i++ {
		i_int2string := fmt.Sprintf("%d", i)
		newMessage := "Streamer update: Hello, World! " + i_int2string + " i am streamer"

		mu.Lock()
		message = newMessage
		mu.Unlock()

		time.Sleep(2 * time.Second)

		//-- Log the new message even if no GET requests are being received
		logger := createLogger()
		logger.Info("Streamer log update",
			"message", newMessage,
		)
	}
}
