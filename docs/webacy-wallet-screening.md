# Webacy wallet screening

The `geth` node optionally exposes `webacy_screenWallet`, a JSON-RPC method that
requests Webacy's risk assessment for an EVM address on **BSC mainnet**
(`chain=bsc`). This is a lookup only: it does not screen, block, or change
transactions or consensus. Do not use it as a testnet assessment.

Set `WEBACY_API_KEY` in the node process environment before startup. With no key,
the method is not registered. Obtain a key from the Webacy Developer Portal;
keep it out of source control, command history, and client applications. IPC has
access to registered methods. To use HTTP, explicitly include `webacy` in
`--http.api` (and any other namespaces you need), for example:

```sh
export WEBACY_API_KEY='your-key'  # Prefer a secret manager in production
geth --http --http.api eth,net,web3,webacy
```

Call the node's JSON-RPC endpoint:

```sh
curl -X POST http://localhost:8545 -H 'Content-Type: application/json' \
  --data '{"jsonrpc":"2.0","id":1,"method":"webacy_screenWallet","params":["0x0fa09c3a328792253f8dee7116848723b72a6d2e"]}'
```

The result is Webacy's full JSON response, including `overallRisk` and `issues`
when provided. The address is sent to Webacy; calls consume your plan's quota.
A pending assessment (HTTP 202), rate limit (429), authentication failure,
timeout, malformed response, or other upstream failure returns an RPC error,
not a risk decision. Retry pending or transient errors according to Webacy's
limits. Applications must define their own policy and handle unknown or missing
risk data safely. Webacy may also classify an address as a contract or token.

The RPC interface does not authenticate clients. Access to this method allows
callers to spend your Webacy quota and disclose addresses to Webacy. Keep IPC
permissions restrictive and protect any HTTP/WS exposure with network access
controls and authentication; enabling the namespace does not secure it.
See https://docs.webacy.com/screen-a-wallet-for-risk and
https://docs.webacy.com/api-reference/threat-risks/threat-considerations-for-an-address.
