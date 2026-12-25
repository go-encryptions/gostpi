# gostpi

The substitution S-box that two GOST algorithms share: Pi' of Kuznyechik
(RFC 7801, section 4.1) and of Streebog (RFC 6986, section 6.2). It is imported
by [kuznyechik](https://github.com/go-encryptions/kuznyechik) and
[streebog](https://github.com/go-encryptions/streebog), so the table exists
once.

```go
var pi = gostpi.Table() // [256]byte, a private copy
```

`Table` returns the array by value: no importer can change the table another one
reads.

A look-up indexed by secret data is not constant-time on a machine with a data
cache. This package only holds the constant; the code that indexes it decides
what that means for its callers.

## License

BSD-3-Clause.
