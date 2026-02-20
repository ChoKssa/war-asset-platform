package logging

import (
	"os"

	log "github.com/sirupsen/logrus"
)

func toLogrusLevel(lvl Level) log.Level {
	switch lvl {
	case LevelPanic:
		return log.PanicLevel
	case LevelFatal:
		return log.FatalLevel
	case LevelError:
		return log.ErrorLevel
	case LevelWarn:
		return log.WarnLevel
	case LevelDebug:
		return log.DebugLevel
	case LevelTrace:
		return log.TraceLevel
	case LevelInfo:
		fallthrough
	default:
		return log.InfoLevel
	}
}

func toLogrusFields(f Fields) log.Fields {
	if f == nil {
		return log.Fields{}
	}
	lf := make(log.Fields, len(f))
	for k, v := range f {
		lf[k] = v
	}
	return lf
}

// LogSystemEvent logs system events with a specific level, message, component, and additional fields.
// It includes a timestamp, environment variable, and the component name in the log entry.
// The log level determines the severity of the event, and the message provides context.
// If the log level is Fatal or Panic, the application will exit after logging.
func LogSystemEvent(level Level, msg, component string, fields Fields) {
	lf := toLogrusFields(fields)
	lf["type"] = "system"
	lf["component"] = component
	lf["env"] = os.Getenv("ENV")

	entry := log.WithFields(lf)

	switch toLogrusLevel(level) {
	case log.ErrorLevel:
		entry.Error(msg)
	case log.WarnLevel:
		entry.Warn(msg)
	case log.FatalLevel:
		entry.Fatal(msg)
	case log.PanicLevel:
		entry.Panic(msg)
	case log.DebugLevel:
		entry.Debug(msg)
	case log.InfoLevel:
		entry.Info(msg)
	case log.TraceLevel:
		entry.Trace(msg)
	default:
		entry.Info(msg)
	}
}
