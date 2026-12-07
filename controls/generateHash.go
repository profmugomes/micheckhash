// Copyright (c) 2024-2026 Murilo Gomes <profmugomes.com.br>. All Rights Reserved.

// Licensed under the PolyForm Strict License 1.0.0.
// See LICENSE.md for details.

package controls

import (
	"io"
	"hash"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
)	

func GetHash(sTipoHash string, file io.Reader) string {
	var hashsum hash.Hash

	switch sTipoHash {
	case "md5":
		hashsum = md5.New()
	case "sha1":
		hashsum = sha1.New()
	case "sha256":
		hashsum = sha256.New()
	case "sha512":
		hashsum = sha512.New()
	default:
		hashsum = md5.New()
	}

	if _, err := io.Copy(hashsum, file); err != nil {
		return ""
	}

	hashInBytes := hashsum.Sum(nil)
	return hex.EncodeToString(hashInBytes)
}
