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

Use the existing Ubuntu 24.04.4 WSL2 instance for the initial prototype (WSL 2.5.10,
kernel 6.6.87.2). No dedicated VM or external VPS exists. Never label it as Singapore.
Review concrete networking, firewall, SSH and tunnel activation changes with the owner
before applying them. Preserve Docker networking and SSH host-key verification.
Keep private keys, credentials and generated client configurations out of version control.

Stage 1 was approved and verified: WSL WireGuard, two scoped INPUT rules, Windows
split tunnel and WireGuard's explicitly approved temporary service-only WFP filters.
Client configuration is outside the workspace under LOCALAPPDATA/SismulNet; preserve
it and the server key. Stage 3 monitoring was separately approved after SSH/PAM preflight and is now verified:
only 10.8.1.1:2222, status-only authentication and the local Go dashboard. Its default SSH
service/socket masks and rollback are documented. Stage 2 forwarding/NAT additions still
require separate approval. Preserve the live tunnel and monitor; see
docs/STAGE1_VERIFICATION.md and docs/STAGE3_VERIFICATION.md for measured results.

Device management was separately approved and verified: sismul-manage on
10.8.1.1:2223, a dedicated pinned Windows identity, and only the argument-free JSON
management helper through sudo. The reconciler may add/remove its owned peers in
10.8.1.3–254. Preserve the original status identity/service, server key and .2 peer.
No forwarding/NAT, Windows route/firewall, Docker or WSL mode changes were authorized.
See docs/DEVICE_MANAGEMENT_REVIEW.md for scope/rollback and docs/DEVICE_MILESTONE.md
for actual results. The database-backed localhost dashboard is on port 8081. It now
requires sign-in (bcrypt, PostgreSQL sessions, user/admin roles); see
docs/PROPOSAL_STATUS.md for what is implemented versus still pending approval.

For the university demo, use scripts/windows/Start-Demo.ps1; docs/DEMO.md records
startup, endpoint-only recovery and current verification limits. Endpoint discovery
is read-only. Changed-address repair, WSL shutdown/restart rehearsals and Stage 2 in
docs/STAGE2_REVIEW.md still require separate approval. The isolated-client test was
approved and passed: a new web-issued Linux client completed a handshake, pinged the gateway,
appeared active, and lost access after web revocation. Its namespace/interface/secrets
were removed; see docs/CLIENT_TEST_VERIFICATION.md. Never activate overlapping Windows tunnels.
