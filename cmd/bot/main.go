package main

import (
	"os"
	"time"

	"github.com/Onder7994/tg_post_publisher_go/internal/config"
	"github.com/Onder7994/tg_post_publisher_go/internal/logger"
	"github.com/Onder7994/tg_post_publisher_go/internal/state"
	"github.com/Onder7994/tg_post_publisher_go/internal/tg"
	"github.com/Onder7994/tg_post_publisher_go/internal/wp"
)

func main() {
	cfgPath := "bot_config.ini"
	if v := os.Getenv("BOT_CONFIG"); v != "" {
		cfgPath = v
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		panic(err)
	}

	log := logger.NewJSON(cfg.LoggerName)
	log.Info().Str("config", cfgPath).Msg("bot starting")

	store, err := state.NewSQLite(cfg.DBPath, cfg.DBTable, cfg.DBColumn)
	if err != nil {
		log.Fatal().Err(err).Msg("state init")
	}
	if err := store.EnsureSchema(); err != nil {
		log.Fatal().Err(err).Msg("ensure schema")
	}

	wpClient := wp.NewClient(cfg.WPBaseURL, cfg.WPEndpoint)

	sender, err := tg.NewSender(cfg.TGBotToken, cfg.TGChannelID)
	if err != nil {
		log.Fatal().Err(err).Msg("telegram init")
	}

	ticker := time.NewTicker(cfg.ScrapeInterval)
	defer ticker.Stop()

	for {
		func() {
			post, err := wpClient.GetLatestPost()
			if err != nil {
				log.Warn().Err(err).Msg("get latest post failed")
				return
			}

			seen, err := store.Has(post.PostURL)
			if err != nil {
				log.Warn().Err(err).Msg("state check failed")
				return
			}
			if seen {
				return
			}
			if err := sender.SendPost(post.PostTitle, post.PostURL, post.PostLogo); err != nil {
				log.Error().Err(err).Str("url", post.PostURL).Msg("send to telegram failed")
				return
			}

			if err := store.Insert(post.PostURL); err != nil {
				log.Error().Err(err).Str("url", post.PostURL).Msg("state insert failed")
				return
			}

			log.Info().
				Str("url", post.PostURL).
				Str("title", post.PostTitle).
				Msg("post sent to channel")
		}()
		<-ticker.C
	}
}
