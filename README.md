<div align="center">

# drip

**DCA on-chain. From your terminal. Without giving anyone your keys.**

```
$ drip create --from USDC --to PEPE --amount 10 --every 1h --chain base
✓ job drp_01HZX...  active  next run in 59m 58s
```

[![Go](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Built on Base](https://img.shields.io/badge/built_on-Base-0052FF)](https://base.org)

</div>

---

## Why drip

Existing DCA tools are SaaS — you give them your keys, your data, and your trust.
`drip` runs **locally**, signs **locally**, and dies when you close the terminal.

- 🔑 **Non-custodial**: your encrypted keystore, never leaves your machine
- ⚡ **Multi-chain**: Base, Ethereum, Arbitrum, Optimism, Polygon
- 🪶 **Tiny fee**: 0.25% per swap — that's it
- 🧠 **Best route**: powered by 0x — splits across Uniswap, Aerodrome, Curve automatically
- 💻 **CLI native**: cron, systemd, tmux — your shell, your rules

## Install

```bash
brew install infinichain-io/tap/drip   # soon
go install github.com/infinichain-io/drip/cmd/drip@latest
```

## Quick start

```bash
drip init                              # create or import wallet
drip create \
  --chain base \
  --from USDC --to PEPE \
  --amount 10 --every 1h \
  --slippage 1% --runs 30

drip list                              # see active jobs
drip run                               # start the scheduler
drip history --job drp_01HZX...
```

## How it works

```
  ┌────────────┐     ┌──────────────┐     ┌──────────┐
  │  drip CLI  │────▶│  0x Swap API │────▶│   Base   │
  └────────────┘     └──────────────┘     └──────────┘
       │                     │
       ▼                     ▼
  encrypted              best route
  keystore             (uniswap, etc)
```

Every interval:

1. Fetch quote from 0x with your slippage
2. Build & sign the tx locally with your keystore
3. Broadcast to the chain
4. Log the execution in `~/.drip/history.db`

## Fees

`drip` takes **0.25%** of every swap as an integrator fee via 0x. Transparent on every quote.
That's how this stays free, open source, and non-custodial.

## Security

- Private keys encrypted with scrypt + AES (Ethereum standard keystore)
- Password prompted at daemon start, never written to disk
- 100% open source — read every line before you trust it

## Status

🟡 **Pre-alpha.** Don't drip your life savings yet.

## License

MIT © Infinichain
