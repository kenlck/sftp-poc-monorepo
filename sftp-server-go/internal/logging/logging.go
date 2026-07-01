package logging

import (
	"io"
	"log"
	"os"
	"strings"
)

type Logger struct {
	connection *log.Logger
	debug      *log.Logger
	debugOn    bool
}

func New(debug bool) *Logger {
	if env := os.Getenv("LOG_LEVEL"); strings.EqualFold(env, "debug") {
		debug = true
	}
	return &Logger{
		connection: log.New(os.Stdout, "sftp-dev-server: ", log.LstdFlags),
		debug:      log.New(os.Stdout, "sftp-dev-server: debug: ", log.LstdFlags),
		debugOn:    debug,
	}
}

func (l *Logger) Startup(listen string, userCount int) {
	l.connection.Printf("starting on %s with %d user(s)", listen, userCount)
}

func (l *Logger) Connect(username, method string) {
	l.connection.Printf("connect user=%q auth=%s", username, method)
}

func (l *Logger) Disconnect(username string) {
	l.connection.Printf("disconnect user=%q", username)
}

func (l *Logger) AuthFailure(username, reason string) {
	l.connection.Printf("auth failed user=%q reason=%s", username, reason)
}

func (l *Logger) SFTP(username, operation, path string) {
	if !l.debugOn {
		return
	}
	l.debug.Printf("user=%q op=%s path=%q", username, operation, path)
}

func (l *Logger) SetOutput(w io.Writer) {
	l.connection.SetOutput(w)
	l.debug.SetOutput(w)
}

func (l *Logger) DebugEnabled() bool {
	return l.debugOn
}
