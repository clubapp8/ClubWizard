# Base version

ClubWizard started from `core/` of arman-vpn-client (GPL-3.0) at commit
`984fcea2a2380bb9f591a52d60accb70f5726a7d`, with these changes:

- the module path is `github.com/clubapp8/ClubWizard`;
- every product name, binary name, environment variable and path was renamed
  (`clubwizard`, `clubwizard-tun`, `CLUBWIZARD_*`);
- the Android runner `cmd/fxcore` is part of this repository.

Wire-level names that were renamed too (they are not compatible with the old ones):
the relay header `X-ClubWizard-Relay`, the update variables `CLUBWIZARD_UPDATE_SERVER`,
`CLUBWIZARD_SIGNING_KEY` and `CLUBWIZARD_SIGNING_KEY_FILE`, and the Linux desktop IDs
`com.clubapp8.clubwizard(.tun)`.

## Rename map

Used by [doc/SYNC-UPSTREAM.md](doc/SYNC-UPSTREAM.md) to rename base-project sources before comparing them.
One `old => new` pair per line, applied top to bottom (specific names first). The module path is
replaced separately, from the first line of the base `go.mod`. This list was rebuilt from the part 1
notes, not from the original rename commands: on the first sync, check it (see the leftover check
in the sync guide) and complete it.

```text
armanlife => clubapp8
arman-vpn-tun => clubwizard-tun
arman-vpn-core => clubwizard
arman-vpn => clubwizard
ARMAN_ => CLUBWIZARD_
X-Arman-Relay => X-ClubWizard-Relay
Arman => ClubWizard
arman => clubwizard
```
