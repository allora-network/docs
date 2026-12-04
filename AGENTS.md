# AGENTS.md

## Dependencies & Runbooks

Cross-service upstream and downstream dependencies for this repository are tracked in the separate [`allora-network/service-dependency-runbooks`](https://github.com/allora-network/service-dependency-runbooks) repository ([`docs.md`](https://github.com/allora-network/service-dependency-runbooks/blob/master/docs.md)).

- Before changing any public API, schema, event, proto, auth, secret, config, or deployment contract, read [`docs.md`](https://github.com/allora-network/service-dependency-runbooks/blob/master/docs.md) and this repository's operational/CI docs (e.g., `README.md` or `docs/runbooks/` if created).
- If a change adds, removes, or alters an upstream/downstream dependency or cross-service contract, you **must** update `allora-network/service-dependency-runbooks` in the same piece of work.
- If a change alters how this service is deployed, operated, migrated, or recovered, you **must** update this repository's operational/CI docs (e.g., `README.md` or `docs/runbooks/` if created) in the same PR.
