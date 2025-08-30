package gopool

const (
	defaultScaleThreshold = 1
)

// Config is used to config pool,
type Config struct {
	ScaleThreshold int32
}

func NewConfig() *Config {
	c := &Config{
		ScaleThreshold: defaultScaleThreshold,
	}
	return c
}
