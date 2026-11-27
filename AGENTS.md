# SismulNet development standards

- Write conventional, idiomatic Go. Clarity, correctness and essential security come first.
- Keep functions focused and names descriptive. Add short, natural comments for important
  functions and decisions whose purpose is not obvious from the code.
- Explain networking assumptions, trust boundaries and failure handling. Do not narrate
  each line or add repetitive documentation.
- Use straightforward control flow, standard formatting and consistent error handling.
  Check errors at process, network and file boundaries; never log secret configurations.
- Keep the structure minimal. Add packages only for real responsibility boundaries;
  avoid generic wrappers, speculative interfaces and premature design patterns.
- Retain NodeDriver: it separates the control plane from the node transport and allows
  migration from the local prototype to a VPS.
- Preserve working behavior unless a concrete requirement or defect justifies a change.
  Keep major functions understandable enough to explain during the university demo.
- Run focused tests for changed behavior. Report actual results and clearly identify
  mocked checks, real infrastructure checks and anything still unverified.

## Current deployment

The real node is the existing Ubuntu 24.04.4 WSL2 instance (WSL 2.5.10, kernel
6.6.87.2). No dedicated VM or external VPS exists. Never label it as Singapore.
Review concrete networking, firewall, SSH and tunnel activation changes with the owner
before applying them. Preserve Docker networking and SSH host-key verification.
Keep private keys, credentials and generated client configurations out of version control.

Approved and verified (see docs/FINAL_VERIFICATION.md): WireGuard tunnel with the Windows
client as the protected management peer .2; status/management SSH only on
10.8.1.1:2222/2223 from .2; the Go wg-peerctl helper with CAP_NET_ADMIN and no sudo;
the SISMULNET-* firewall (peer isolation, private ranges blocked, NAT egress via eth0,
IPv6 dropped, ip_forward=1 persisted) installed by scripts/node/provision-node.sh with
deploy/nodes/local-wsl.env; the wg-quick drop-in that removes a stale wg0 and restores
managed peers; schema v3 in PostgreSQL; the admin account (password file in
LOCALAPPDATA/SismulNet/control-plane). The control plane runs on 127.0.0.1:8081 via
scripts/windows/Start-Demo.ps1. The restart rehearsal (wsl --terminate/--shutdown) was
approved once and passed; repeating it, endpoint repair after an address change,
firewall changes, and anything on real VPSs still need the owner's approval.
docs/PROPOSAL_STATUS.md is the requirement checklist; keep it current.
Never activate overlapping Windows tunnels.
