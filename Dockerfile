FROM golang AS builder

WORKDIR /app
ENV CGO_ENABLED=1

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build geth & bootnode
RUN go mod tidy
RUN make geth
RUN go build -o ./build/bin/bootnode ./cmd/bootnode

# Build create-validator
WORKDIR /app/create-validator
RUN go mod tidy
RUN go build -o /create-validator ./main.go

# Build transfer tool
WORKDIR /app/transfer
RUN go mod tidy
RUN go build -o /tf ./main.go

# Pack binaries
WORKDIR /app
RUN mkdir -p /chain/bin
RUN cp ./build/bin/geth /chain/bin/
RUN cp ./build/bin/bootnode /chain/bin/
RUN cp /create-validator /chain/bin/
RUN cp /tf /chain/bin/
RUN cp -r ./scripts /chain/bin/


# ===================== Runtime =========================

# alpine 动态 glibc ARM 二进制在 Alpine 上不可靠
FROM ubuntu
WORKDIR /app

# copy binaries
COPY --from=builder /chain /data/chain
RUN chmod -R +x /data/chain
RUN echo "alias ll='ls -l'" >> /etc/bash.bashrc

# Install tools
RUN apt-get update && \
    apt-get install -y --no-install-recommends curl wget git lsof bash jq bc expect busybox libc6-dev telnet tree iputils-ping dnsutils ca-certificates vim less screen && rm -rf /var/lib/apt/lists/*

EXPOSE 8545 8546 30303 30303/udp
