# Go LLM Router: Route Models to Providers

A small Go demo of the routing decision in front of LLM providers: read the model name from a chat request and choose a provider address.

Full write-up: https://muhammadrauf.com/go-llm-router-model-routing/

## Scope, read first

This is a decision demo, not a working proxy. It never forwards a request to any provider. It parses the model field, matches three exact names (gpt-4 and gpt-3.5-turbo to the OpenAI address, claude-3 to the Anthropic address), sends everything else to a local address on port 11434, logs the choice, and returns a JSON receipt. There is no failover, retry, cost or latency routing, streaming, authentication, or API key handling, whatever the requirements document imagines.

## Features

- POST only chat completions endpoint on port 8080
- Exact model name routing with a local default branch
- Standard library only, Go 1.20+

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-LLM-Router.git
cd Go-LLM-Router
go run src/main.go
```

## Testing

One unit test exists in the tests folder. As shipped it declares package main in a separate folder from the source, so it cannot import the router and the usual test flow will not compile against it. The test was read, not run, on 2026-12-27 because Go was unavailable in the checking environment.

## Limitations

- No forwarding: clients receive a receipt, never a completion
- Unknown, empty, misspelled, or capitalised model names silently fall through to the local address
- Hardcoded model list, no configuration or reload
- No failover, retry, health checks, cost or latency routing, streaming, or timeouts
- Request body read with no size limit; messages parsed but never validated
- No authentication, header scrubbing, or provider key injection
- Package main in src with a local module name, not importable as a library

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Real forwarding with failover, reloadable model mapping, and loud unknown model errors are the highest value first fixes.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related LLM and AI automation work: https://muhammadrauf.com/ai-solutions/
