# sql-tunnels

This repository is no longer maintained. The code is now in [rudder-go-kit](https://github.com/rudderlabs/rudder-go-kit/tree/main/sqltunnels), from version v0.91.0.

To move, replace the start of each import path:

- Old: `github.com/rudderlabs/sql-tunnels/`
- New: `github.com/rudderlabs/rudder-go-kit/sqltunnels/`

Before you move:

- The exported names are the same, and normal calls still compile. DSNs with an invalid port or no user now return an error.
- Do not link both `driver/ssh` packages into one binary. Each one registers the `sql+ssh` driver, and the second registration panics.
- rudder-go-kit uses the AGPL-3.0 licence. This repository uses Apache-2.0.

Published versions of this module get no more fixes.
