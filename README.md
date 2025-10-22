Generate stabs from proto
```bash
protoc --go_out=. --go-grpc_out=. \
  --go_opt=paths=source_relative \
  --go-grpc_opt=paths=source_relative \
  pb/kaspawalletd.proto
```

Run kaspad
```bash
 cargo run --release --bin kaspad -- --testnet --utxoindex --rpclisten-borsh=default --rpclisten-json=default --loglevel=kaspa_grpc_server=warn 
```

Create wallet with wallet cli and use KaspaAdress and KaspaAdressPassword in main_test.go

Run kaspa wallet daemon
```bash
cargo run --package kaspa-wallet-daemon --bin kaspa-wallet-daemon -- --password "123" --name kaspa --network-id "testnet-10"
```

Run tests
```bash
 go test .
```