# ccp-fixture-go-env

Minimal Go HTTP fixture used by [Peteskiis/cluster-infra](https://github.com/Peteskiis/cluster-infra) e2e suite `12-compute-env-go.sh` (#165). Exercises `ccp compute deploy` autodetect + `.env` autoload + env-source precedence.

## Routes

- `GET /env/<KEY>` → plain-text value of `os.Getenv(KEY)` (empty if unset)
- `GET /health` → 200 OK

## Pinning

The e2e suite checks out a specific commit SHA, not `main`. Bumps require updating both the upstream tag (`e2e-v1`) and the SHA in `tests/e2e/12-compute-env-go.sh`.
