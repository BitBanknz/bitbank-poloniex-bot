package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BitBanknz/bitbank-poloniex-bot/internal/bitbank"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/bot"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/config"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/exchange/poloniex"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/state"
)

func main() {
	once := flag.Bool("once", false, "run one polling cycle and exit")
	flag.Parse()

	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := state.Open(cfg.StateFile)
	if err != nil {
		log.Fatalf("open state: %v", err)
	}

	runner := bot.Runner{
		Config:   cfg,
		BitBank:  bitbank.NewClient(cfg.BitBankAPIURL),
		Exchange: poloniex.NewClient(cfg),
		State:    store,
		Logger:   log.Default(),
	}
	if *once {
		if err := runner.RunOnce(ctx); err != nil {
			log.Fatalf("run once: %v", err)
		}
		return
	}
	for {
		if err := runner.RunOnce(ctx); err != nil {
			log.Printf("run cycle failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(cfg.PollInterval):
		}
	}
}
