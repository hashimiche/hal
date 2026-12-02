# HAL CLI Lifecycle Model

Status: Draft contract for command consistency. Documentation-only until implemented in code.

## Why This Exists

This file is the source of truth for HAL CLI lifecycle semantics.

When command behavior changes, keep this file and `.github/copilot-instructions.md` aligned.

## Current Command Inventory (Observed via `hal ... --help`)

### Global (non-product)

| Namespace | Commands |
|---|---|
| `hal` | `boundary`, `consul`, `nomad`, `obs`, `terraform` (alias `tf`), `vault`, `mcp`, `capacity`, `catalog`, `daisy`, `delete`, `status`, `version`, `completion` |

### Product namespaces

| Product namespace | Subcommands | Lifecycle expression today |
|---|---|---|
| `hal aap` | `create`, `update`, `delete`, `status` | Product lifecycle is command-based (`create`/`update`/`delete`/`status`). |
| `hal boundary` | `create`, `delete`, `status`, `logs`, `obs`, `mariadb`, `ssh` | Product lifecycle is command-based (`create`/`delete`) with `--update` on `create`. Feature lifecycle is action-based (`status|enable|disable|update`) with hidden compatibility flags. Observability artifacts are managed explicitly via `hal boundary obs <create|update|delete|status>`. |
| `hal consul` | `create`, `delete`, `status`, `logs`, `obs` | Product lifecycle is command-based (`create`/`delete`) with `--update` on `create`. Observability artifacts are managed explicitly via `hal consul obs <create|update|delete|status>`. |
| `hal nomad` | `create`, `delete`, `status`, `logs`, `obs`, `job` | Product lifecycle is command-based (`create`/`delete`) with `--update` on `create`. Feature command `job` remains action-based. Observability artifacts are managed explicitly via `hal nomad obs <create|update|delete|status>`. |
| `hal obs` | `create`, `delete`, `status`, `logs` | Product lifecycle is command-based (`create`/`delete`) with `--update` on `create`. |
| `hal terraform` (alias `hal tf`) | `create`, `delete`, `status`, `logs`, `obs`, `agent`, `api-workflow` (alias `api`), `workspace` | Product lifecycle is command-based (`create`/`delete`) with `--update` on `create`. Twin lifecycle is target-based via `--target primary|twin|both` on `create`/`update`/`delete`/`status`. Terraform observability artifacts are managed under `hal terraform obs <create|update|delete|status>`. |
| `hal vault` | `create`, `delete`, `status`, `logs`, `obs`, `audit`, `database`, `jwt`, `k8s`, `ldap`, `oidc`, `pki`, `aap`, `agentic-iam` (alias `agentic`) | Product lifecycle is command-based (`create`/`delete`) with `--update` on `create`. `--edition ent-hsm --mode prod` selects the create-owned SoftHSM runtime. Feature lifecycle is action-based (`status|enable|disable|update`) with hidden compatibility flags. Observability artifacts are managed explicitly via `hal vault obs <create|update|delete|status>`. |
| `hal mcp` | `create`, `update`, `delete`, `status`, `policy` | Product lifecycle is command-based (`create`/`update`/`delete`). `policy` is read-only today. |

`logs` is an observation command, not a lifecycle verb: `hal <product> logs [--tail N] [--component NAME]` prints recent logs, never changes the lab, and is annotated `hal.mcp/readonly` (ADR 0003). `hal status --json` is the machine-readable form of `hal status`.

## Target Command Model

Intent:

- Product resources use `create`, `update`, `delete`, `status`.
- Product features use `enable`, `update`, `disable`, `status`.
- Exceptions are explicit and documented in this file.

### Product-level verbs (target)

| Product | Target lifecycle verbs | Notes |
|---|---|---|
| `hal aap` | `create`, `update`, `delete`, `status` | Local container lifecycle only. |
| `hal vault` | `create`, `update`, `delete`, `status` | Replace product `deploy/destroy` with `create/delete`; add explicit `update`. |
| `hal mcp` | `create`, `update`, `delete`, `status` | Consolidate `up/down` into `create/delete`; add explicit `update` if needed for reconfiguration. |
| `hal tfe` (or `hal terraform` if alias retained) | `create`, `update`, `delete`, `status` | Align Terraform Enterprise product lifecycle. |
| `hal boundary` | `create`, `update`, `delete`, `status` | Align product lifecycle. |
| `hal consul` | `create`, `update`, `delete`, `status` | Align product lifecycle. |
| `hal nomad` | `create`, `update`, `delete`, `status` | Align product lifecycle. |
| `hal obs` | `create`, `update`, `delete`, `status` | Align product lifecycle. |

### Feature-level verbs (target)

| Product feature command | Target lifecycle verbs | Notes |
|---|---|---|
| `hal vault k8s` | `enable`, `update`, `disable`, `status` | Keep HashiCorp-style engine/integration enablement model. |
| `hal vault pki` | `enable`, `update`, `disable`, `status` | Owns the PKI mounts, managed key, and SoftHSM token state. It auto-detects a create-owned `ent-hsm` runtime; `--hsm` asserts it and `--no-hsm` opts out. |
| `hal vault ldap` | `enable`, `update`, `disable`, `status` | Same as above. |
| `hal vault oidc` | `enable`, `update`, `disable`, `status` | Same as above. |
| `hal vault jwt` | `enable`, `update`, `disable`, `status` | Same as above. |
| `hal vault aap` | `enabled` (preferred), plus `oidc` lifecycle `enable`, `update`, `disable`, `status` | Configure Vault JWT auth for local AAP OIDC integration. |
| `hal vault database` | `enable`, `update`, `disable`, `status` | Same as above. `--k8s` flag extends enable/update/disable onto the shared KinD cluster using a dedicated `kubernetes-db/` Vault auth mount. The MariaDB backend uses the shared `hal-vault-mariadb` (see Shared Vault MariaDB Convention). |
| `hal vault audit` | `enable`, `update`, `disable`, `status` | Same as above. |
| `hal vault agentic-iam` (alias `agentic`) | `enable`, `update`, `disable`, `status` | ADR 0004. `enable` checks every prerequisite (Vault Enterprise 2.1.0+ licensed with Agentic IAM, a running Authentik 2026.8.0+, host port 8092 free) before changing anything, and refuses with the fix. `update` re-applies everything and always recreates the chat and demo agent containers. Consumer `vault-agentic-iam` of the shared Authentik and of `hal-vault-mariadb`. `enable` and `update` remove the images built from earlier sources. `disable` keeps the current one (a build cache). `hal delete` removes it. |
| `hal boundary mariadb` | `enable`, `update`, `disable`, `status` | Target resource behavior fits feature model. |
| `hal boundary ssh` | `enable`, `update`, `disable`, `status` | Target resource behavior fits feature model. |
| `hal vault obs` | `create`, `update`, `delete`, `status` | Observability artifacts are modeled as a managed feature resource. |
| `hal consul obs` | `create`, `update`, `delete`, `status` | Observability artifacts are modeled as a managed feature resource. |
| `hal nomad obs` | `create`, `update`, `delete`, `status` | Observability artifacts are modeled as a managed feature resource. |
| `hal boundary obs` | `create`, `update`, `delete`, `status` | Observability artifacts are modeled as a managed feature resource. |
| `hal terraform agent` | `enable`, `update`, `disable`, `status` | Treat as product feature. |
| `hal terraform api-workflow` (alias `api`) | `enable`, `update`, `disable`, `status` | Treat as product feature. |
| `hal terraform vcs-workflow` | `enable`, `update`, `disable`, `status` | Treat as product feature. |
| `hal terraform obs` | `create`, `update`, `delete`, `status` | Observability artifacts are modeled as a managed feature resource (Prometheus targets + Grafana dashboard artifacts). |
| `hal mcp policy` | n/a | Introspection/export command for HAL MCP runtime answer/tool policy; not a managed lifecycle resource. |

## Password Retrieval Command Family (Target)

Add a password discovery command per product namespace:

- `hal <product> password status`

Examples:

- `hal vault password status`
- `hal mcp password status`
- `hal tfe password status` (or `hal terraform password status` depending on final namespace choice)
- `hal boundary password status`
- `hal consul password status`
- `hal nomad password status`
- `hal obs password status`

## Update Semantics and `--target`

### Replace most `--force` behavior with `update`

Rationale:

- `--force` hides intent and mixes multiple behaviors.
- `update` communicates reconciliation explicitly.
- This aligns with CRUD-style discoverability and docs.

Contract:

- Product: `create`, `update`, `delete`, `status`.
- Feature: `enable`, `update`, `disable`, `status`.
- `update` reconciles existing state to desired state without full teardown unless implementation requires it.

### Scoped updates

When a scope controls multiple components, allow selective update:

- `hal <scope> update --target <component-id>`
- Example: `hal obs update --target hal-grafana`

Rules:

- `--target` is optional.
- No target means update all components in that scope.
- `<component-id>` maps to stable internal IDs (container/service/resource names used by HAL).
- Invalid target fails fast and prints allowed target values.

## Single Source of Truth for Shared Values

HAL provisions multi-container product stacks, and the same identity, endpoint,
credential, image, and path values are consumed by many sibling commands within
a product package (create, delete, status, twin, agent, api/vcs workflow, saml,
obs, foundation). Hardcoding those literals per file causes silent configuration
drift: one command bootstraps `org=hal` while another looks for `org=hal-org`,
and the stack appears healthy while downstream flows fail. This class of bug is
expensive to diagnose because nothing errors at the duplication site.

Rule for every product package under `cmd/<product>/`:

1. Each product owns one `defaults.go` file that declares every value shared
	across more than one file in that package, plus every identity / credential /
	endpoint / URL flag default — even when currently referenced once — because
	those are the values users and downstream automation depend on staying stable.
2. Cobra flag defaults AND their `if !cmd.Flags().Changed(...)` fallback
	overrides MUST reference the same constant. Never repeat the literal in both
	the `StringVar(..., "<literal>", ...)` default and the fallback assignment.
3. Cross-product values (e.g. the Docker network name) live in `internal/global`
	(`global.HalNetName`, `global.HalNetStaticIP`) and are referenced, never
	re-declared inside a product package.
4. Genuinely feature-local values that are used in exactly one file and have no
	identity/credential/endpoint meaning (e.g. a single workflow's demo project
	name) may remain inline in that file.
5. Twin / secondary-instance defaults that intentionally mirror the primary
	(image, version, encryption password, admin identity) reference the primary
	constants so an upgrade in one place propagates; only the values that are
	deliberately different (twin org, twin container name) stay as local literals.

`cmd/terraform/defaults.go` is the reference implementation. The same pattern is
now applied across every product package — `terraform`, `vault`, `consul`,
`nomad`, `observability`, `plus` and `boundary` each own a `defaults.go`. The
Docker network name is never written as a `"hal-net"` literal in a product
package; it always comes from `global.HalNetName`. When adding a new product
package, create its `defaults.go` first and wire every shared value through it.

## Shared KinD Cluster Convention

Several `hal vault` features can run simultaneously on the same KinD cluster.
Each feature that uses `--k8s` must follow these rules:

### Auth mount isolation
Every feature that enables Vault Kubernetes auth owns a **dedicated** auth mount.
No two features share a mount. Sharing a mount means the second feature to `enable`
overwrites the Kubernetes CA/token config for the first, and the first feature's
`disable` tears down auth for the second.

| Feature | Vault auth mount |
|---------|-----------------|
| `hal vault k8s` | `kubernetes/` |
| `hal vault database --k8s` | `kubernetes-db/` |
| `hal vault pki --k8s` | `kubernetes-pki/` |

When adding a feature that enables Vault Kubernetes auth, register a new mount
path here and in `cmd/vault/defaults.go`. Never reuse an existing mount.
`hal vault pki --pqc` uses scoped issuance tokens and does not enable Vault
Kubernetes auth, so it has no auth mount.

### Co-tenant cluster teardown guard
Before running `kind delete cluster`, every `disable` path must check whether
the other features' namespaces are still active and preserve the cluster if any
are. The canonical namespace list to check:

| Namespace | Owned by |
|-----------|---------|
| `app1` | `hal vault k8s` |
| `db-app` | `hal vault database --k8s` |
| `pki-demo` | `hal vault pki --k8s` |
| `pki-acme-demo` | `hal vault pki --acme` |
| `hal-pqc` | `hal vault pki --pqc` |
| `hal-crypto-agility` | `hal vault pki --agility` |

When the guard preserves the cluster, the `disable` path must still delete its
**own** namespace(s) before returning. A feature that leaves its namespace
behind after disable would be reported as "still active" by every other
feature's guard, and no disable path could ever remove the cluster.

`hal vault delete` is exempt from the co-tenant guard — it is a full ecosystem
teardown and always removes the cluster. It is not exempt from the ownership
rule below.

### Cluster ownership (the lab invariant)
HAL's cluster is named `kind`, because `writeHALKindConfig()` sets no `name:`.
That is also kind's default, so a user who ran a plain `kind create cluster` has a
cluster with the same name, the same `io.x-k8s.kind.cluster` label and the same
`kind-control-plane` node. Neither the name nor the label says who created it.

A cluster is **HAL's** only if it is named `kind` **and** at least one of its node
containers is attached to `hal-net` (`global.IsHALKindCluster`).
`ensureHALKindCluster()` creates the cluster on `hal-net` and then always connects
every node to it; a plain `kind create cluster` does neither. The check reads the
container engine (`ps -a` by label, then `inspect`), so it works for stopped nodes
and does not depend on the `kind` CLI.

Every path that detects, reuses or deletes a cluster goes through that test:

- Deleting goes through `global.DeleteKindClusters` / `global.DeleteHALKindClusters`
  and nowhere else. `kind delete cluster` always passes `--name`, never relies on
  the current default or on `KIND_CLUSTER_NAME`, and falls back to removing only
  the node IDs of the cluster that passed the test.
- Detecting uses `halKindClusterRunning()` / `global.HALKindClusterExists`. A
  foreign cluster counts as "no HAL cluster", so `status` does not report it and
  `disable` does not delete it.
- `ensureHALKindCluster()` refuses to reuse a foreign cluster named `kind`. Attaching
  a user's node to `hal-net` would make it pass the test, and a later `hal delete`
  would remove it. If the new node cannot be attached to `hal-net`, the cluster just
  created is rolled back, because it would otherwise be stranded.
- `hal delete` / `hal daisy` list the foreign clusters they left alone.

A HAL cluster whose nodes were manually detached from `hal-net` is no longer
recognized. Remove it with `kind delete cluster`.

Never `exec.Command("kind", "delete", ...)` or match `kind get clusters` output with
`strings.Contains(out, "kind")` in a command: the second also matches `kind-dev`.

### Port map
All `--k8s` features share the same KinD cluster config (`writeHALKindConfig()`
in `cmd/vault/helper.go`). All host port mappings are declared upfront:

| Host port | KinD NodePort | Feature |
|-----------|--------------|---------|
| `8088` | `30080` | `hal vault k8s` |
| `8089` | `30082` | `hal vault pki --k8s` |
| `8090` | `30083` | `hal vault pki --acme` |
| `8091` | `30084` | `hal vault database --k8s` |
| `8093` | `30085` | `hal vault pki --pqc` |
| `8094` | `30086` | `hal vault pki --agility` Traditional |
| `8095` | `30087` | `hal vault pki --agility` Hybrid key exchange |
| `8096` | `30088` | `hal vault pki --agility` Hybrid + PQC certificate |
| `8097` | `30089` | `hal vault pki --agility` Pure PQC (experimental) |

When adding a new `--k8s` feature, reserve the next available pair and add it
to `writeHALKindConfig()` so the port is pre-mapped on any existing cluster.
Host port `8092` is taken by the Agentic IAM chat (`hal-agentic-iam-chat`,
`http://agentic.localhost:8092`), which is not on KinD: the next pair starts
at `8098` (8093 is reserved for PQC PKI; 8094–8097 are reserved for crypto agility).

### Network
KinD nodes must be on `hal-net` so Vault and other HAL containers can reach the
API server. All `--k8s` enable paths must call `ensureHALKindCluster()` rather
than invoking `kind create` directly. That helper:

1. Sets `KIND_EXPERIMENTAL_DOCKER_NETWORK` and `KIND_EXPERIMENTAL_PODMAN_NETWORK`
   (the Podman provider ignores the Docker env).
2. Connects every KinD node to `hal-net` if it is missing after create or reuse.
3. Resolves container IPs from the `hal-net` NIC only. Inspecting every attached
   network concatenates addresses when the node is dual-homed (`kind` + `hal-net`).

### Teardown discovery
`hal delete` / `hal daisy` must not depend on `kind get clusters` succeeding.
Older kind CLIs index `.Labels` as a map; Podman 6 stores Labels as a slice, so
that command fails with `cannot index slice/array with type string`. Teardown
therefore asks the engine, not the kind CLI: `ps -a --filter label=io.x-k8s.kind.cluster`
for the node IDs, then `inspect` (whose `Config.Labels` is a map on every engine) for
each node's cluster label and networks. If the `kind` CLI is missing or fails, the
HAL cluster's own node IDs are removed with `rm -f`. Nodes of other clusters are never
swept, and the shared `kind` network is only removed when no kind node still uses it.

## Multipass VM Teardown

HAL VMs are named `hal-*`: `hal-nomad`, `hal-boundary-ssh`, `hal-vault-os`. Every
path that deletes one (`hal delete`, `hal daisy`, `hal nomad delete`/`update`,
`hal boundary delete`/`ssh disable|update`, `hal vault os disable|update`) calls
`global.DeleteMultipassVM(name)`, which runs `multipass delete --purge <vm>`.

Never run a bare `multipass purge`: it permanently removes **every** instance in the
Deleted state, including VMs the user deleted on purpose and may still want to
`multipass recover`. Dry-run messages print `global.MultipassDeleteCommand(name)`
so the text cannot drift from the real call.

## Vault SoftHSM Runtime Ownership

`hal vault create --edition ent-hsm --mode prod` selects an Enterprise HSM
source image, builds `hal-vault-softhsm:latest`, and boots Vault with the
PKCS#11 `kms_library` configuration present from its first start. The product
lifecycle owns the runtime container, image, Raft volume, and production state.

`hal vault pki` owns only the feature layer: the PKI mounts and roles, the Vault
managed-key registration, and SoftHSM token data under the Vault data volume.
It auto-selects managed-key-backed CAs when the running Vault version contains
`ent.hsm`; `--hsm` is a hard assertion and `--no-hsm` forces software-backed
CAs. HSM intent and runtime checks must complete before an update tears down a
working PKI deployment.

`hal vault pki disable` removes feature-owned HSM state but leaves the runtime
container and image intact. `hal vault delete` removes the create-owned runtime
image after the Vault container is gone. PKI code must never swap or rebuild the
Vault container.

## Shared Vault MariaDB Convention

`hal-vault-mariadb` is a shared service counted per consumer, like Authentik and
GitLab (ADR 0004). Its key in `~/.hal/shared-services.json` is `vault-mariadb`.

| Consumer | Owned by | Vault mount |
|----------|----------|-------------|
| `vault-database` | `hal vault database` (MariaDB backend) | `database/` |
| `vault-agentic-iam` | `hal vault agentic-iam` | `agentic-db/` |

Rules for every consumer (helpers in `cmd/vault/database-mariadb.go`):

1. `enable` calls `ensureVaultMariaDB()`: a running container is reused, a
   stopped one restarted, and only a missing one started fresh (which resets the
   consumer list). Never run or remove the container directly.
2. Each consumer owns its own Vault mount and broker user. Root keeps its fixed
   lab password, so Vault's `rotate-root` only ever rotates a broker.
3. `disable` revokes and unmounts its own mount, drops its own broker and data,
   then calls `releaseVaultMariaDB()`, which removes the container only when no
   other consumer remains.

`hal vault delete` is exempt: every consumer is a Vault lab, so it removes the
container and clears the key. `hal boundary mariadb --with-vault` is not a
consumer; it depends on `hal vault database`'s `database/creds/dba-role`.

A `disable` acts on the shared container only when its consumer is
registered: a lab that was never enabled leaves it alone, even with an empty
consumer list (a container started before counting belongs to
`hal vault database`).

## Shared Authentik Consumers

The Authentik stack (`hal-authentik-*`) is a shared service under the
`authentik-idp` key. `enable` starts it only when it is absent and never
restarts it under other consumers; `disable` stops it, volumes included, only
when no other consumer remains.

| Consumer | Owned by | Its Authentik objects |
|----------|----------|-----------------------|
| `vault-oidc` | `hal vault oidc` | `hashicorp-vault` app, groups `admin`/`user-ro`, alice, bob |
| `vault-agentic-iam` | `hal vault agentic-iam` | apps `hal-chat`, `hal-demo-agent`, `vault-agentic`, actor `finance-agent`, groups `finance`/`engineering`/`sales`, charlie (alice and bob are shared) |
| `tfe-saml` / `tfe-bis-saml` | `hal tf saml` | the TFE SAML apps |

A consumer that needs a newer Authentik than the running one refuses with the
fix (disable the other consumers so the next `enable` starts the new tag)
rather than restarting it. `hal vault delete` deregisters both Vault consumers,
and removes the Agentic IAM lab's objects when Authentik stays up for
`hal tf saml`.

## Migration Policy

- New UX/docs should prefer explicit `update` over `--force`.
- Legacy docs may mention removed `--force` flows, but the CLI should not keep active `--force` aliases unless there is a hard technical reason.
- New features should not introduce new `--force` flags unless there is a hard technical reason.

## Documentation Maintenance Rule

Whenever CLI behavior, verbs, or lifecycle semantics change:

1. Update this file: `docs/cli-lifecycle-model.md`.
2. Update `.github/copilot-instructions.md` with concise policy deltas and a pointer back to this file.
3. If contributor-facing behavior changed, reflect it in `README.md`.
4. Update LLM-oriented markdown guidance so AI assistants do not emit stale commands:
	- `LLM_CONTEXT.md`
	- `.github/copilot/skills/**/*.md`
	- MCP command docs under `docs/commands/mcp*.md` and `docs/commands/mcp.md`
5. Update MCP implementation/fixtures when syntax changes affect generated command guidance:
	- `cmd/mcp/ops_api.go`
	- `cmd/mcp/testdata/*_help_snapshot.json`
	- `HAL_MCP_CONTRACT.json` if response contract/schema changed

## Post-quantum PKI lab

`hal vault pki [enable|update|disable|status] --pqc` selects isolated ML-DSA-65
PKI and a stock NGINX/OpenSSL ML-KEM-768 mutual-TLS lab. `--pqc` implies
Kubernetes; explicit `--k8s` remains accepted. No action means read-only status
and a copy-pasteable Next Step. Requires a running licensed Vault Enterprise
2.2.0+ deployment, provisioned through `hal vault create`; never replace its runtime.
Enable creates its own mounts and checks their live schemas before CA generation.
No pre-existing PKI mount is required; failed issuance removes only newly created mounts.
`enable` preserves a completed deployment; `update` reconciles roles, rotates leaf
credentials and restarts workloads while retaining CAs. Conventional PKI/ACME/HSM
options cannot be mixed with PQC. Mounts `hal-pqc-root`/`hal-pqc-int` and namespace
`hal-pqc` are separately owned; no Vault Kubernetes auth mount is needed.

Register `hal-pqc` in every co-tenant teardown guard. Shared KinD reserves host
8093 → NodePort 30085; existing clusters without that mapping use an explicit
`kubectl --context kind-kind -n hal-pqc port-forward --address 127.0.0.1
service/frontend 8093:8443`, preserving co-tenants. PQC disable preserves the shared
cluster and distribution images; product/global lifecycle handles final cluster
cleanup. `--pqc-image` selects the stock NGINX image, pinned by digest by default;
`--kind-node-image` controls new nodes. No custom TLS image build is needed.
Status is deployment readiness, never cryptographic proof. See
[Vault PKI](commands/vault-pki.md).

## Browser crypto agility lifecycle

`hal vault pki enable|update|status|disable --agility` provisions missing
conventional PKI and PQC lab prerequisites and owns two dedicated browser
roles, namespace `hal-crypto-agility`, and local credentials under
`~/.hal/crypto-agility`. Ownership markers track which prerequisites agility
created. Disable removes those prerequisites and preserves resources that
already existed; an owned KinD cluster is removed only when no other user
namespace remains. The conventional and PQC CA teardown/rebuild paths refuse
to run while agility is active. Status is read-only; dry-run creates no state.
Traditional uses Vault RSA + X25519; Hybrid key exchange uses Vault RSA +
X25519MLKEM768; Hybrid + PQC certificate uses Vault ML-DSA-65 +
X25519MLKEM768; experimental Pure PQC uses Vault ML-DSA-65 + MLKEM768.
The one NGINX application has four TLS listeners because a one-port SNI setup
did not enforce distinct groups in the tested runtime. Existing KinD clusters
are never recreated to add the four ports; use one loopback port-forward for
8094:8443, 8095:8444, 8096:8445 and 8097:8446 if mappings are missing. Trust roots
are installed and removed only by the user. See
[Vault PKI](commands/vault-pki.md#browser-facing-crypto-agility-demo---agility).
