package logger

import (
	"io"
	"log"
)

var debug bool

// SetDebug enables the logger when set to true. Default is false.
func SetDebug(debugSetting bool) {
	mu.Lock()
	defer mu.Unlock()

	debug = debugSetting
	if debug {
		log.SetOutput(defaultOutput)
	} else {
		log.SetOutput(io.Discard)
	}
}

// GetDebug returns the current debug setting.
func GetDebug() bool {
	mu.RLock()
	defer mu.RUnlock()

	return debug
}
