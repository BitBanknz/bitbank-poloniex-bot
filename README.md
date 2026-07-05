# BitBank Poloniex Bot

Open-source Go follower bot for BitBank forecasts on Poloniex Spot.

The bot polls BitBank public signals, filters them by configured pairs and
confidence, and places market orders on Poloniex when live trading is explicitly
enabled. It starts in dry-run mode and is intended as a small auditable example,
not as financial advice or a profit guarantee.

## Safety defaults

- `BITBANK_DRY_RUN=true` by default.
- Live trading requires `BITBANK_DRY_RUN=false`, `BITBANK_ALLOW_LIVE_TRADING=true`,
  and `BITBANK_CONFIRM_LIVE_TRADING=I_UNDERSTAND`.
- Sell orders are disabled unless `BITBANK_ALLOW_SELL=true` and a base quantity is
  configured. This avoids accidental full-position liquidation.
- Duplicate signals are persisted in `BITBANK_STATE_FILE` so a restart does not
  immediately repeat the same order.

## Quick start

```sh
go run ./cmd/bitbank-poloniex-bot -once
```

Example dry run:

```sh
export BITBANK_PAIRS=BTC_USDT,ETH_USDT,SOL_USDT
export BITBANK_ORDER_QUOTE_AMOUNT=25
export BITBANK_MIN_CONFIDENCE=0.60
go run ./cmd/bitbank-poloniex-bot
```

Live trading, after reviewing the code and exchange permissions:

```sh
export POLONIEX_API_KEY=...
export POLONIEX_API_SECRET=...
export BITBANK_DRY_RUN=false
export BITBANK_ALLOW_LIVE_TRADING=true
export BITBANK_CONFIRM_LIVE_TRADING=I_UNDERSTAND
go run ./cmd/bitbank-poloniex-bot
```

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `BITBANK_API_URL` | `https://bitbank.nz` | BitBank API base URL. |
| `BITBANK_PAIRS` | `BTC_USDT,ETH_USDT,SOL_USDT` | Comma-separated BitBank pairs. |
| `BITBANK_POLL_INTERVAL` | `1m` | Poll loop interval. |
| `BITBANK_MIN_CONFIDENCE` | `0.55` | Minimum signal confidence. |
| `BITBANK_ORDER_QUOTE_AMOUNT` | `25` | Quote amount for buy orders. |
| `BITBANK_ORDER_BASE_AMOUNT` | empty | Base quantity for sell orders. |
| `BITBANK_ALLOW_SELL` | `false` | Enable market sells when a sell signal appears. |
| `BITBANK_STATE_FILE` | `state/bitbank-poloniex-bot.json` | Signal de-duplication state. |
| `POLONIEX_BASE_URL` | `https://api.poloniex.com` | Poloniex REST API base URL. |
| `POLONIEX_API_KEY` | empty | Poloniex API key. |
| `POLONIEX_API_SECRET` | empty | Poloniex API secret. |

## Notes

BitBank pairs use `BASE_QUOTE` format such as `BTC_USDT`. Poloniex spot uses the
same `BASE_QUOTE` convention.

This project intentionally keeps the strategy simple: it follows BitBank's latest
public `buy` and `sell` signals rather than training local models. Add exchange
filters, minimum notional checks, and portfolio-aware sizing before using it with
meaningful capital.
