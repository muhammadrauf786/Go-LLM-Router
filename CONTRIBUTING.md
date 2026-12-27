# Contributing

Thanks for your interest in Go LLM Router.

## Setup

- Go 1.20 or newer
- go run src/main.go

## Process

- Open an issue first for routing, failover, or API changes.
- Unknown models must never silently reroute without a loud signal.
- Add tests for fallback, case, empty model, bad JSON, and wrong method.
