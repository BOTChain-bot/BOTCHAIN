#!/usr/bin/env bash
set -e

BASE_DIR=${BASE_DIR:-"/data/chain"}
BIN_DIR=${BIN_DIR:-"/data/chain/bin"}
KEYS_DIR=${KEYS_DIR:-"/data/app/keys"}
DATA_DIR=${DATA_DIR:-"/data/app/node"}
HTTP_PORT=${HTTP_PORT:-8545}
WS_PORT=${WS_PORT:-8546}
DB_ENGINE=${DB_ENGINE:-leveldb}
GC_MODE=${GC_MODE:-full}
MINER_GAS_PRICE=${MINER_GAS_PRICE:-100000000}
MINER_GAS_LIMIT=${MINER_GAS_LIMIT:-100000000}
HTTP_API=${HTTP_API:-"eth,net,web3,debug,txpool,trace"}
WS_API=${WS_API:-"eth,net,web3,debug,txpool,trace"}
SYNC_MODE=${SYNC_MODE:-snap}
METRICS_PORT=${METRICS_PORT:-6060}
PPROF_PORT=${PPROF_PORT:-7060}
P2P_PORT=${P2P_PORT:-30303}

if [ -d "$DATA_DIR" ] && [ $(ls -A "$DATA_DIR" | grep -v lost+found | wc -l) -ne 0 ]; then
    echo "初始化目录已存在，禁止重复初始化：$DATA_DIR"
else
    echo "开始初始化网络..."
    mkdir -p "${DATA_DIR}"
    cp -f $BASE_DIR/config-src/config.toml $DATA_DIR/
    cp -f $BASE_DIR/config-src/genesis.json $DATA_DIR/

    $BIN_DIR/geth init \
    --datadir "${DATA_DIR}" \
    --state.scheme hash \
    "${DATA_DIR}/genesis.json" > "$DATA_DIR/init.log" 2>&1
fi

echo "==> Starting node..."
echo "HTTP: ${HTTP_PORT}, WS: ${WS_PORT}"
echo ""

VALIDATOR_IP=$(getent hosts chain-node-validator-first-0.chain-node-validator-first.bohr-test.svc.cluster.local | awk '{ print $1 }')
ENODE_URL="enode://${NODE_TXT}@${VALIDATOR_IP}:30303"
echo "Bootstrap node: $ENODE_URL"

cd $DATA_DIR && $BIN_DIR/geth \
    --config ${DATA_DIR}/config.toml \
    --datadir "${DATA_DIR}" \
    --port "${P2P_PORT}" \
    --rialtohash ${RIALTO_HASH} \
    --bootnodes "${ENODE_URL}" \
    --override.passedforktime 0 \
    --override.lorentz 0 \
    --override.maxwell 0 \
    --http --http.addr 0.0.0.0 --http.port ${HTTP_PORT} --http.api "${HTTP_API}" \
    --ws --ws.addr 0.0.0.0 --ws.port ${WS_PORT} --ws.api "${WS_API}" \
    --syncmode full \
    --gcmode archive \
    2>&1 &

sleep 5
tail -100f /data/app/node/clog.log

