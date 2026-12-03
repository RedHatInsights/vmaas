# Security

## VMaaS Hashing 

### Table of our hashes 

Audited for PQC readiness. VMaaS code does not choose a hash algorithm for any security control. Where a security control uses SHA-256 the algorith is set by Red Hat or our tooling (these cases are listed below as exceptions)

| Location                                        | Algorithm                 | Purpose                                                | Why it is not an issue                                                                                                                                |
|-------------------------------------------------|---------------------------|--------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------|
| `vmaas/reposcn/repodata.checksum.py`            | MD5 / SHA-1 / SHA256      | Verify downloaded repo metadata                        | Auth is provided by TLS and entitlement-cert auth to the CDN. **Note:** This **must** be revisted if repomd.xml signature verification is ever added. |  
| `vmaas/reposcan/redhatreleasegraph/modeling.py` | SHA-256                   | `release_graph.checksum` change detection              | Only used to skip DB updates for unchanged graphs and not exposed via the API                                                                         |
| `vmaas/reposcan/exporter.py`                    | SipHash (Python built-in) | Duplication IDs for summary strings in the SQLite dump | Internal row identifiers for deduplication                                                                                                            |
| `vmaas-go/go/mod`                               | xxHash                    | Prometheus client internals                            | Hashing for metrics                                                                                                                                   |


### Exceptions

These all use SHA-256. Chosen by Red Hat or tooling. 

- CSAF Vex signatures (`vmaas/common/signature_verifier.py`): verifcation library refuses signatures made with MD5 or SHA-1
- Base images (`Dockerfile`): SHA-256
- Dependency locks (`requirements-build.txt`, `requirements-extra.txt`, `poetry.lock`, `rpms.lock.yaml`, `vmas-go/go.sum`) : SHA-256 
