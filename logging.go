package logger

import (
	"log"
	"os"
	"sync"
)

var (
	mu            sync.RWMutex
	defaultOutput = log.Writer()
)

// Print writes a log message, and an optional error, when debug is enabled.
func Print(message string, err error) {
	mu.RLock()
	defer mu.RUnlock()

	if !debug {
		return
	}

	name := applicationName
	log.Printf("%s | LOG: %v", name, message)
	if err != nil {
		log.Printf("%s | ERROR: %v", name, err)
	}
}

// Fatal writes the fatal message and optional error, then exits the application.
// It always writes to the default output, also when debug is off and Print is silenced.
func Fatal(message string, err error) {
	mu.RLock()
	name := applicationName
	out := log.Writer()
	if !debug {
		out = defaultOutput
	}
	mu.RUnlock()

	l := log.New(out, "", log.LstdFlags)
	l.Printf("%s | FATAL: %v", name, message)
	if err != nil {
		l.Printf("%s | ERROR: %v", name, err)
	}
	os.Exit(1)
}
