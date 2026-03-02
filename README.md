# Fast Stock Checker

A simple CLI tool for checking stock prices and company info, using [Finnhub API](https://finnhub.io/).

## Setup

Get a free API key at [finnhub.io](https://finnhub.io/) and set it as an environment variable:

```bash
# Linux/Mac
export FINNHUB_API_KEY=your_api_key
 
# Windows PowerShell
$env:FINNHUB_API_KEY="your_api_key"
```

## Build & Run

```bash
go build -o fsc ./cmd
./fsc AAPL -p
```

## Usage

```
fsc <SYMBOL> [flags]
```

| Flag | Description |
|------|-------------|
| `-p`, `--price` | Show current price, daily change and range |
| `-i`, `--info` | Show company profile (name, industry, market cap, etc.) |

If no flag is provided, `-p` is used by default.

## Examples

```bash
fsc AAPL              # Apple price (default)
fsc MSFT -p           # Microsoft price
fsc GOOGL -i          # Google info
fsc TSLA -p -i        # Tesla both
```