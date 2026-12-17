# fxcore

Headless runner for the ClubWizard core, started by the 8 VPN Android app as a child process.

```
libfxcore.so -data-dir <files>/firefox -listen 127.0.0.1:1819 -country fastest -transport h2
```

It prints `FXCORE_READY <host:port>` when its private API is up. The API is protected by the
token in `<data-dir>/local-api.token` (header `X-Local-Token`). It stops on SIGTERM or when
its standard input closes.

Flags: `-data-dir` (required), `-listen`, `-country`, `-transport` (h2, h3, h1), `-ip-version`,
`-upstream` (local SOCKS5 proxy that carries every connection to Mozilla), `-off`, `-verbose`, and `-log-format text|json` (default `text`; `json` writes one JSON object per log line).
