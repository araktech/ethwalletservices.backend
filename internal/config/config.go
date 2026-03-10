package config

type Application struct {
	HTTPPort    string
	SecretKey   string
	AuthFlag    bool `json:",string"`
	PprofSwitch bool `json:",string"`
}

type ApolloConf struct {
	Apollo `ini:"Apollo"`
}

type Apollo struct {
	Prefix  string `ini:"Prefix"`
	Dynamic string `ini:"Dynamic"`
	Cluster string `ini:"Cluster"`
	Address string `ini:"Address"`
	Secret  string `ini:"Secret"`
	Backup  string `ini:"Backup"`
}
