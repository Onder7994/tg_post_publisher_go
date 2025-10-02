package config

import (
	"fmt"
	"time"

	"gopkg.in/ini.v1"
)

type Config struct {
	WPBaseURL      string
	WPEndpoint     string
	ScrapeInterval time.Duration

	DBPath      string
	DBTable     string
	DBColumn    string
	TGBotToken  string
	TGChannelID string
	LoggerName  string
}

func Load(path string) (*Config, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load ini: %w", err)
	}

	interval := cfg.Section("wordpress").Key("SCRAPE_INTERVAL").MustInt(60)

	return &Config{
		WPBaseURL:      cfg.Section("wordpress").Key("BASE_WP_URL").String(),
		WPEndpoint:     cfg.Section("wordpress").Key("API_EP_URL").String(),
		ScrapeInterval: time.Duration(interval) * time.Second,

		DBPath:   cfg.Section("database").Key("DB_PATH").String(),
		DBTable:  cfg.Section("database").Key("DB_TABLE_NAME").String(),
		DBColumn: cfg.Section("database").Key("DB_COLUMN_NAME").String(),

		TGBotToken:  cfg.Section("telegram").Key("BOT_TOKEN").String(),
		TGChannelID: cfg.Section("telegram").Key("CHANNEL_ID").String(),

		LoggerName: cfg.Section("logger").Key("BOT_LOGGER_NAME").String(),
	}, nil
}
