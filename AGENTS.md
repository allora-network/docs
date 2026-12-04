# AGENTS.md

## Dependencies & Runbooks

Cross-service upstream and downstream dependencies for this repository are tracked in `allora-network/service-dependency-runbooks` (`docs.md`).

- Before changing any public API, schema, event, proto, auth, secret, config, or deployment contract, read `allora-network/service-dependency-runbooks/docs.md` (and any operational runbooks in this repository).
- If a change adds, removes, or alters an upstream/downstream dependency or cross-service contract, you **must** update `allora-network/service-dependency-runbooks` in the same piece of work.
- If a change alters how this service is deployed, operated, migrated, or recovered, you **must** update this repository's runbooks in the same PR.
