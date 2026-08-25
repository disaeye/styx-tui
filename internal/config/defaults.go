package config

// Default returns a Config populated with system defaults according to design §8.2 / §4.4.
func Default() Config {
	return Config{
		Core: CoreConfig{
			API:    "http://127.0.0.1:9090",
			Secret: "",
		},
		Proxy: ProxyConfig{
			HTTP:   "http://127.0.0.1:7890",
			Socks5: "socks5://127.0.0.1:7891",
		},
		Language: "auto",
		Health: HealthConfig{
			Timeout:     5000,
			Concurrency: 8,
			Nodes:       []string{},
			Targets: []HealthTarget{
				{Name: "GitHub API", URL: "https://api.github.com", Expected: "403", Group: ""},
				{Name: "OpenAI API", URL: "https://api.openai.com/v1/models", Expected: "401", Group: ""},
				{Name: "Anthropic API", URL: "https://api.anthropic.com/v1/models", Expected: "405", Group: ""},
				{Name: "Docker Hub", URL: "https://registry-1.docker.io/v2/", Expected: "401", Group: ""},
				{Name: "NPM Registry", URL: "https://registry.npmjs.org", Expected: "200", Group: ""},
				{Name: "PyPI", URL: "https://pypi.org/", Expected: "200", Group: ""},
				{Name: "Crates.io", URL: "https://crates.io/api/v1", Expected: "403", Group: ""},
				{Name: "Go Proxy", URL: "https://proxy.golang.org", Expected: "200", Group: ""},
			},
		},
		Delay: DelayConfig{
			URL:      "https://www.gstatic.com/generate_204",
			Expected: "204",
			Timeout:  5000,
		},
	}
}
