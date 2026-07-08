# BOT Chain

**BOT Chain** is an EVM-compatible Layer-1 blockchain built for AI and DePIN applications, offering roughly ~0.75s block times and near-zero transaction fees. It is a fork of [BNB Smart Chain (bnb-chain/bsc)](https://github.com/bnb-chain/bsc) — itself a fork of [go-ethereum](https://github.com/ethereum/go-ethereum) — using the **Parlia** (Proof-of-Staked-Authority) consensus engine.

[![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go)](go.mod)
[![License: GPL/LGPL](https://img.shields.io/badge/License-GPLv3%20%2F%20LGPLv3-blue)](COPYING)

## Table of Contents

- [About BOT Chain](#about-bot-chain)
- [Network Information](#network-information)
- [Building from Source](#building-from-source)
- [Running a Node](#running-a-node)
- [Running a Validator (Docker)](#running-a-validator-docker)
- [Repository Structure](#repository-structure)
- [Tooling (`cmd/`)](#tooling-cmd)
- [Testing](#testing)
- [Security](#security)
- [Audits](#audits)
- [Contributing](#contributing)
- [License](#license)
- [Community & Links](#community--links)

## About BOT Chain

BOT Chain is an EVM-compatible Layer-1 designed to serve AI and Decentralized Physical Infrastructure (DePIN) workloads, combining fast block times with negligible fees while retaining full Ethereum tooling compatibility. Because it is derived from BNB Smart Chain, it runs the Parlia Proof-of-Staked-Authority consensus engine and supports the familiar go-ethereum (`geth`) node software, RPC APIs, and smart-contract tooling.

- **Website:** <https://www.botchain.ai>
- **Developer Docs:** <https://dev-docs.botchain.ai/docs/Developers/quick-guide/>

This repository tracks upstream BSC at fork version `v1.5.13`.

## Network Information

| Parameter | Testnet | Mainnet |
| --- | --- | --- |
| Chain ID | `968` | `677` |
| RPC (HTTPS) | `https://rpc.bohr.life` | `https://rpc.botchain.ai` |
| RPC (WSS) | — | `wss://ws-rpc.botchain.ai` |
| Debug WSS | — | `wss://ws-rpc-debug.botchain.ai/` |
| Explorer | <https://scan.bohr.life/> | <https://scan.botchain.ai/> |
| Faucet | <https://faucet.botchain.ai/basic> | — |
| Bridge | — | <https://bridge.botchain.ai> |
| DEX | — | <https://dex.botchain.ai> |
| Official Wallet | — | <https://wallet.botchain.ai> |

## Building from Source

### Prerequisites

- **Go 1.24** or later (see the `go` directive in [`go.mod`](go.mod) for the authoritative version).
- A C compiler (for cgo-based dependencies) and standard build tooling (`make`, `git`).
- Optional, for `make devtools`: `solc` and `protoc` must be installed separately.

### Build Targets

This repository uses a standard go-ethereum-style `Makefile`. The most useful targets are:

| Target | Description |
| --- | --- |
| `make geth` | Builds the main `geth` node binary (`build/ci.go install ./cmd/geth`); output goes to `./build/bin/geth`. |
| `make faucet` | Builds the faucet tool. |
| `make all` | Builds all packages and executables. |
| `make test` | Runs the test suite (`build/ci.go test -timeout 1h`). |
| `make truffle-test` | Builds docker images and runs integration tests via docker compose. |
| `make lint` | Runs the configured linters (`build/ci.go lint`). |
| `make fmt` | Runs `gofmt -s -w` across all `.go` files. |
| `make clean` | Cleans the Go build cache and build artifacts. |
| `make devtools` | Installs dev tooling (`stringer`, `gencodec`, `protoc-gen-go`, `abigen`; also expects `solc` and `protoc` installed separately). |
| `make docker` | Builds a Docker image using the root `Dockerfile`. |
| `make help` | Lists all available targets. |

To build just the node:

```bash
make geth
# resulting binary: ./build/bin/geth
```

## Running a Node

The commands below are illustrative and follow standard `geth` conventions. Adjust the network ID, data directory, and RPC settings to match your deployment. For a fully-configured setup (including `config.toml` and `genesis.json`), see the [Docker deployment path](#running-a-validator-docker).

**Testnet (Chain ID 968):**

```bash
./build/bin/geth \
  --networkid 968 \
  --datadir ./node-testnet \
  --http --http.addr 0.0.0.0 --http.port 8545 \
  --http.api eth,net,web3,txpool,parlia
```

**Mainnet (Chain ID 677):**

```bash
./build/bin/geth \
  --networkid 677 \
  --datadir ./node-mainnet \
  --http --http.addr 0.0.0.0 --http.port 8545 \
  --http.api eth,net,web3,txpool,parlia
```

> Running against the public network requires the correct `genesis.json` and peer configuration. Refer to the assets under `docker/app/config/` and the [Developer Docs](https://dev-docs.botchain.ai/docs/Developers/quick-guide/) for network-specific configuration.

## Running a Validator (Docker)

The `docker/` directory contains everything needed to run a containerized validator node:

- `docker/app/` — deployment assets, including `node_generate_key.sh` (generates validator BLS/nodekey material), `node_validator_start.sh`, `bls_expect.sh`, and a `config/` directory with `config.toml` and `genesis.json`.
- `docker/docker-compose_validator.yaml` — a Docker Compose definition for running a validator node in a container.

The Compose file exposes a configurable environment-variable interface:

| Variable | Purpose |
| --- | --- |
| `BASE_DIR` | Base directory for the deployment. |
| `DATA_DIR` | Chain data directory. |
| `BIN_DIR` | Directory containing binaries. |
| `KEYS_DIR` | Directory containing key material. |
| `DB_ENGINE` | Database engine (e.g. `pebble`). |
| `GC_MODE` | Garbage-collection mode. |
| `STATE_SCHEME` | State storage scheme. |
| `SYNC_MODE` | Sync mode. |
| `HTTP_PORT` | HTTP-RPC port (default `8545`). |
| `WS_PORT` | WebSocket-RPC port (default `8546`). |
| `P2P_PORT` | P2P networking port (default `30303`). |
| `METRICS_PORT` | Metrics endpoint port (default `6060`). |
| `PPROF_PORT` | pprof profiling port (default `7070`). |
| `HTTP_API` / `WS_API` | Exposed API namespaces (e.g. `eth,net,web3,debug,txpool,trace,parlia`). |
| `MINER_GAS_PRICE` | Minimum gas price for the miner. |
| `MINER_GAS_LIMIT` | Block gas limit target. |
| `VALIDATOR_INDEX` | Index identifying the validator instance. |

> ⚠️ **Security warning:** `docker-compose_validator.yaml` ships with hardcoded **example** values, including a placeholder password. **Replace all example credentials and secrets with your own secure values before any production use.** Never deploy with the shipped placeholder secrets.

Validator key material can be generated with the provided scripts under `docker/app/` or `scripts/` (e.g. `node_generate_key.sh`).

## Repository Structure

BOT Chain adds the following custom top-level directories on top of the standard BSC/go-ethereum layout:

| Path | Description |
| --- | --- |
| `create-validator/` | A Go CLI tool (`main.go`) for constructing and signing validator-creation transactions against a `StakeHub` contract. The contract ABI is included under `create-validator/abi/`. Build it from source with `go build` (see note below). |
| `transfer/` | A Go CLI transfer utility (`main.go`) for sending native-token transfers. |
| `scripts/` | Operational shell scripts: `node_generate_key.sh`, `node_validator_start.sh`, `node_archive_start.sh`, `bls_expect.sh`. |
| `docker/` | Docker deployment assets (`docker/app/`, config files) and `docker-compose_validator.yaml` for containerized validator setup. |

> **Note on `create-validator/`:** build the tool yourself from source; do not run any pre-built binary that may be present in the directory.

Everything else follows the standard go-ethereum / BSC layout, so anyone already familiar with `geth` will recognize it — e.g. `core/` (blockchain and state), `consensus/` (including `consensus/parlia/`), `eth/` (protocol/backend), `cmd/` (executables), `p2p/`, `rpc/`, `params/`, and so on.

### Building the custom tools

```bash
# Validator-creation CLI
cd create-validator && go build

# Native-token transfer CLI
cd transfer && go build
```

## Tooling (`cmd/`)

The `cmd/` directory contains the project's executables. The most relevant for validators and developers are:

| Command | Description |
| --- | --- |
| `geth` | The main BOT Chain node binary. |
| `abigen` | Generates Go bindings from contract ABIs. |
| `clef` | Standalone account-management and signing daemon. |
| `bootnode` | Lightweight P2P bootstrap node for peer discovery. |
| `evm` | Standalone EVM environment for executing and testing bytecode. |

Additional utilities include `abidump`, `devp2p`, `era`, `ethkey`, `extradump`, `faucet`, `jsutils`, `maliciousvote-submit`, `pyutils`, and `rlpdump`.

## Testing

```bash
# Run the full Go test suite
make test

# Run integration tests (builds docker images, runs via docker compose)
make truffle-test

# Run linters
make lint
```

## Security

If you discover a security vulnerability, please refer to [`SECURITY.md`](SECURITY.md) for the responsible-disclosure process.

## Audits

BOT Chain and its ecosystem have been audited by CertiK:

- **Chain audit:** <https://www.botchain.ai/docs/Chain.pdf>
- **DEX audit:** <https://dex.botchain.ai/docs/Dex-Audit-Report.pdf>
- **Bridge audit:** <https://bridge.botchain.ai/docs/Bridge-Audit-Report.pdf>
- **CertiK Skynet project page:** <https://skynet.certik.com/projects/botchain>

## Contributing

Contributions are welcome. The standard flow is:

1. Fork this repository.
2. Create a feature branch (`git checkout -b my-feature`).
3. Make your changes, keeping code formatted (`make fmt`) and passing (`make lint`, `make test`).
4. Commit and push your branch to your fork.
5. Open a Pull Request, filling out the [`PULL_REQUEST_TEMPLATE`](PULL_REQUEST_TEMPLATE).

Please ensure new code includes tests where appropriate and adheres to the existing go-ethereum coding conventions.

## License

This project inherits the go-ethereum dual-license structure:

- **GNU Lesser General Public License v3.0 (LGPLv3)** for the library packages — see [`COPYING.LESSER`](COPYING.LESSER).
- **GNU General Public License v3.0 (GPLv3)** for the `cmd/geth` and other binaries/executables — see [`COPYING`](COPYING).

## Community & Links

- **Website:** <https://www.botchain.ai>
- **Developer Docs:** <https://dev-docs.botchain.ai/docs/Developers/quick-guide/>
- **Mainnet Explorer:** <https://scan.botchain.ai/>
- **Testnet Explorer:** <https://scan.bohr.life/>
- **Bridge:** <https://bridge.botchain.ai>
- **DEX:** <https://dex.botchain.ai>
- **Official Wallet:** <https://wallet.botchain.ai>
- **Faucet (Testnet):** <https://faucet.botchain.ai/basic>
