package zap

type Field struct{}

type Logger struct{}

type SugaredLogger struct{}

func NewProduction(...Option) (*Logger, error) { return nil, nil }

func String(key string, val string) Field { return Field{} }

func (l *Logger) Info(msg string, fields ...Field)  {}
func (l *Logger) Warn(msg string, fields ...Field)  {}
func (l *Logger) Error(msg string, fields ...Field) {}
func (l *Logger) Debug(msg string, fields ...Field) {}
func (l *Logger) With(fields ...Field) *Logger      { return nil }

func (l *Logger) Sugar() *SugaredLogger { return nil }

func (s *SugaredLogger) Info(args ...interface{})                       {}
func (s *SugaredLogger) Warn(args ...interface{})                       {}
func (s *SugaredLogger) Error(args ...interface{})                      {}
func (s *SugaredLogger) Debug(args ...interface{})                      {}
func (s *SugaredLogger) Infow(msg string, keysAndValues ...interface{}) {}

type Option struct{}
