package log

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type LogLevel byte

const (
	DBG LogLevel = iota
	INF
	WRN
	ERR
	FTL
)

func (ll LogLevel) String() string {
	switch ll {
	case DBG:
		return ColorWhite + "Debug" + ColorReset
	case INF:
		return ColorCyan + "Info" + ColorReset
	case WRN:
		return ColorYellow + "Warn" + ColorReset
	case ERR:
		return ColorRed + "Error" + ColorReset
	default:
		return ColorWhite + strconv.FormatInt(int64(ll), 10) + ColorReset
	}
}

const DefaultLogFileTimeFormat = "2006-01-02_15-04-05"

var DefaultLogger = NewLogger("", DBG, DBG, "")

// Regex for color codes
var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

type fileWriter struct {
	file *os.File
}

func createFileWriter(file *os.File) *fileWriter {
	return &fileWriter{
		file: file,
	}
}

func (f fileWriter) Write(p []byte) (n int, err error) {
	// Remove ansi colors codes from file output
	output := ansiRegex.ReplaceAllString(string(p), "")
	return f.file.WriteString(output)
}

type Logger struct {
	fileLogger    *log.Logger
	consoleLogger *log.Logger

	timestampFormat string

	maxFileLevel    LogLevel
	maxConsoleLevel LogLevel
}

// NewLogger Create a [Logger]
//
// Parameters:
//   - maxFileLevel: The maximum level to log ( in file )
//   - maxConsoleLevel: The maximum level to display in the stdout ( can be different from [maxLevel] )
//   - filePath: The file to log to. Can be empty string if no file logging is desired.
func NewLogger(prefix string, maxFileLevel LogLevel, maxConsoleLevel LogLevel, filePath string) (logger *Logger) {
	const flags = log.Lmsgprefix | log.Ldate | log.Ltime | log.Lmicroseconds

	if prefix != "" {
		prefix = prefix + " "
	}

	logger = &Logger{
		consoleLogger:   log.New(os.Stdout, prefix, flags),
		maxFileLevel:    maxFileLevel,
		maxConsoleLevel: maxConsoleLevel,
	}

	// If no file path provided, just use the logger as-is
	if filePath == "" {
		return
	}

	timestamp := time.Now().Format(DefaultLogFileTimeFormat)

	ext := filepath.Ext(filePath)             // ".txt"
	base := strings.TrimSuffix(filePath, ext) // "./base/dir/log"

	logFilePath := fmt.Sprintf("%s-%s%s", base, timestamp, ext) // "./base/dir/log-2006-01-02_15-04-05.txt"

	mkdirErr := os.MkdirAll(filepath.Dir(logFilePath), 0755)

	if mkdirErr != nil {
		log.Println("Unable to create directory for log file:", logFilePath)
	}

	file, fileErr := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if fileErr != nil {
		log.Println("Unable to create log file:", fileErr)
	} else {
		logger.fileLogger = log.New(createFileWriter(file), prefix, flags)
	}

	return
}

func (l *Logger) Debug(v ...any) {
	l.Log(DBG, v...)
}

func (l *Logger) Debugf(format string, v ...any) {
	l.Log(DBG, fmt.Sprintf(format, v...))
}

func (l *Logger) Info(v ...any) {
	l.Log(INF, v...)
}

func (l *Logger) Infof(format string, v ...any) {
	l.Log(INF, fmt.Sprintf(format, v...))
}

func (l *Logger) Warn(v ...any) {
	l.Log(WRN, v...)
}

func (l *Logger) Warnf(format string, v ...any) {
	l.Log(WRN, fmt.Sprintf(format, v...))
}

func (l *Logger) Error(v ...any) {
	l.Log(ERR, v...)
}

func (l *Logger) Errorf(format string, v ...any) {
	l.Log(ERR, fmt.Sprintf(format, v...))
}

func (l *Logger) Fatal(v ...any) {
	l.Log(FTL, v...)
}

func (l *Logger) Fatalf(format string, v ...any) {
	l.Log(FTL, fmt.Sprintf(format, v...))
}

func (l *Logger) Log(level LogLevel, v ...any) {
	if level == FTL {
		defer log.Fatal(v)
	}

	msg := fmt.Sprint(v...)

	if l.fileLogger != nil && level >= l.maxFileLevel {
		l.fileLogger.Printf("| %14s | %s\r\n", level.String(), msg)
	}

	if level >= l.maxConsoleLevel {
		l.consoleLogger.Printf("| %14s | %s\r\n", level.String(), msg)
	}
}

func (l *Logger) Logf(level LogLevel, format string, v ...any) {
	l.Log(level, fmt.Sprintf(format, v...))
}

func Debug(v ...any) {
	DefaultLogger.Log(DBG, v...)
}

func Info(v ...any) {
	DefaultLogger.Log(INF, v...)
}

func Warn(v ...any) {
	DefaultLogger.Log(WRN, v...)
}

func Error(v ...any) {
	DefaultLogger.Log(ERR, v...)
}

func Fatal(v ...any) {
	DefaultLogger.Log(FTL, v...)
}

func Log(level LogLevel, v ...any) {
	DefaultLogger.Log(level, v...)
}
