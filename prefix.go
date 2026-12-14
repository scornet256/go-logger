package logger

var applicationName = "MyApp"

// SetAppName sets the application name prefix used in the log output. Example:
// <applicationName> | ...
func SetAppName(name string) {
	mu.Lock()
	defer mu.Unlock()

	applicationName = name
}

// GetAppName returns the application name prefix as a string.
func GetAppName() string {
	mu.RLock()
	defer mu.RUnlock()

	return applicationName
}
