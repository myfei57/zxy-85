package cfg

type Config struct {
	HTTPAddr string
	DataDir  string
	WebDir   string
}

func Default() Config {
	return Config{
		HTTPAddr: "127.0.0.1:8090",
		DataDir:  "data",
		WebDir:   "web",
	}
}
