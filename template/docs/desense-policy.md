# Template data policy

This template contains only synthetic data. New products must not introduce
real vendor, customer or host material.

Use these placeholders:

| Item | Value |
|---|---|
| Vendor | `ExampleAV` |
| Products | `EndpointAgent`, `ConsoleServer`, `ManagedEndpoint` |
| Install path | `C:\Program Files\ExampleAV\EndpointAgent` |
| Registry | `HKLM\SOFTWARE\ExampleAV\EndpointAgent` |
| Host | `EXAMPLE-HOST` |
| User | `EXAMPLE\analyst` |
| Domain | `example.local` |
| IPv4 | `10.0.0.10`, `198.51.100.20` (RFC 5737) |
| IPv6 | `2001:db8::10` |
| MAC | `00:00:5E:00:53:01` |
| Files | `EndpointAgent.exe`, `AgentDaemon.exe`, `agent.log`, `config.dat` |

Do not commit:

- real vendor/product names, installer paths or registry keys
- customer hostnames, usernames, domains, IPs, MACs or emails
- real logs, event-log exports, databases, CSV/JSON evidence or file hashes
- vendor BAT/CMD/EXE tools or scripts derived from them
- private keys, tokens, passwords or `.env` files

Run the repository checker before submitting:

```bash
bash scripts/check-pii.sh
```

The full policy is in
[`../../docs/desensitization.md`](../../docs/desensitization.md).
