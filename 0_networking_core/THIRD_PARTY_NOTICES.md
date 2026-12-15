# Third-party dependencies

Direct dependencies identified in the source and module manifest:

| Module | Version | Upstream license |
|---|---|---|
| [quic-go](https://github.com/quic-go/quic-go/tree/v0.59.0) | v0.59.0 | MIT |
| [gozxing](https://github.com/makiuchi-d/gozxing/tree/v0.1.1) | v0.1.1 | Apache-2.0 / MIT (upstream components) |
| [go-qrcode](https://github.com/skip2/go-qrcode/tree/da1b6568686e) | v0.0.0-20200617195104-da1b6568686e | MIT |
| [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto@v0.41.0) | v0.41.0 | BSD-3-Clause |

The x/crypto version is taken from quic-go v0.59.0's module manifest and is now explicitly declared. This is not a recommendation to use older versions indefinitely. Check advisories and verify compatibility before updating.

No dependency source or compiled binaries are bundled. Resolve the complete module graph with `go mod tidy` and `go list -m all`, then collect upstream license texts and notices before distributing binaries. Transitive dependency license and vulnerability review remains pending.
