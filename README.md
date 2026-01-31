# Go Custom LLM Router

![License](https://img.shields.io/badge/license-MIT-blue.svg)

## Description
A high-performance reverse proxy written in Go that sits in front of LLM providers. It parses incoming API requests, determines the target model, and routes traffic accordingly (e.g., sending `gpt-4` to OpenAI and `claude-3` to a mock Anthropic endpoint).

## Features
- **Dynamic Routing:** Examines the JSON payload and proxies to the correct upstream service.
- **High Concurrency:** Built with Go's `net/http` reverse proxy for blazing fast throughput.
- **Failover Logic (Mock):** Demonstrates how to handle fallbacks if a primary endpoint is unavailable.

## Setup
1. Install Go 1.20+
2. Run the tests to ensure everything is working:
```bash
cd tests
go test
```

## Usage
Start the proxy server:
```bash
go run src/main.go
```
Send a request to `localhost:8080/v1/chat/completions` with a JSON payload specifying the `model`.
