# Transfer Helper

A minimal command-line helper for sending native-token transfers from an encrypted Ethereum-compatible keystore.

## Overview

The transfer helper signs and broadcasts a simple value transfer through a configured RPC endpoint. It is intended for operators and developers who need a small, auditable utility for manual transfers without exposing raw private keys in shell history, process lists, or CI logs.

The tool loads the signing key from an encrypted keystore file, reads the password from a local password file, derives the sender address from the decrypted key, and uses that derived address for nonce lookup before signing.

## Key Features

- Keystore-based signing: decrypts a standard encrypted keystore file instead of accepting raw private keys as CLI arguments.
- Sender-safe nonce lookup: derives the sender address from the keystore and requests the pending nonce for that address.
- Input validation: validates recipient address and transfer amount before building the transaction.

## Local Setup

### Prerequisites

- Go 1.24 or newer: https://go.dev/doc/install
- An Ethereum-compatible RPC endpoint.
- An encrypted keystore file and matching password file.

### Install Dependencies

```bash
go mod tidy
```

### Run

```bash
go run . \
  --rpc http://127.0.0.1:8545 \
  --keystore ./keystore/UTC--... \
  --password-file ./password.txt \
  --to 0x0000000000000000000000000000000000000001 \
  --amount 0.01
```

### Verify

```bash
go test ./...
```

## Security Notes

Do not pass raw private keys on the command line. Keep keystore and password files outside shared directories, avoid committing them to source control, and restrict file permissions on production systems.
