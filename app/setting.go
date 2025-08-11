package app

type AppSettings struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type PoolSettings struct {
	Idle     int    `json:"idle"`
	Max      int    `json:"max"`
	Lifetime string `json:"lifetime"`
}

type DatabaseSettings struct {
	Host     string       `json:"host"`
	Port     int          `json:"port"`
	Name     string       `json:"name"`
	Username string       `json:"username"`
	Password string       `json:"password"`
	Pool     PoolSettings `json:"pool"`
}

type WebSettings struct {
	Port         int    `json:"port"`
	ReadTimeout  string `json:"read_timeout"`
	WriteTimeout string `json:"write_timeout"`
	IdleTimeout  string `json:"idle_timeout"`
}

type LogSettings struct {
	Level           int    `json:"level"`
	Format          string `json:"format"`
	TimestampFormat string `json:"timestamp_format"`
	ReportCaller    bool   `json:"report_caller"`
}

type Settings struct {
	App      AppSettings      `json:"app"`
	Database DatabaseSettings `json:"database"`
	Web      WebSettings      `json:"web"`
	Log      LogSettings      `json:"log"`
}
