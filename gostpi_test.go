// SPDX-License-Identifier: BSD-3-Clause

package gostpi

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// digest is the SHA-256 of the 256 bytes Pi'(0) .. Pi'(255). It pins the table
// that kuznyechik and streebog carried, each checked there against the known
// answers of its RFC.
const digest = "46957e9c7524f6f34909ad7dc4aaf2060ce536ec24413efe0f4a02ecf943f757"

func TestTable(t *testing.T) {
	tab := Table()
	sum := sha256.Sum256(tab[:])
	if got := hex.EncodeToString(sum[:]); got != digest {
		t.Fatalf("sha256 = %s, want %s", got, digest)
	}
	var seen [256]bool
	for _, v := range tab {
		if seen[v] {
			t.Fatalf("%d appears twice: not a permutation", v)
		}
		seen[v] = true
	}
}

func TestTableIsACopy(t *testing.T) {
	a := Table()
	a[0]++
	if b := Table(); b[0] != 252 {
		t.Fatalf("Table()[0] = %d after a caller wrote to its copy", b[0])
	}
}
