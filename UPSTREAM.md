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
