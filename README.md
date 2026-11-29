# raccoon-automerge-demo

Public fixture used for a Security Raccoon auto-merge rehearsal.

The module pins:

- `github.com/go-chi/chi/v5` at v5.3.2 (CVE-2026-114437, Medium; fixed in v5.4.0)
- `github.com/gopacket/gopacket` at v1.7.1 ([GHSA-358w-w75h-x6rx](https://github.com/advisories/GHSA-358w-w75h-x6rx), CVE-2026-119299, Medium; patch fix in v1.7.2)
- `github.com/redis/go-redis/v9` at v9.7.1 ([GHSA-92cp-5422-2mw7](https://github.com/advisories/GHSA-92cp-5422-2mw7), CVE-2025-29923, Low; patch fix in v9.7.3)

The required status check is the workflow job named `ci`.
