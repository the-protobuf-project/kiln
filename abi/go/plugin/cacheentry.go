// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"encoding/binary"
	"hash/fnv"
)

// encodeEntry returns the bytes of an entry: cacheMagic, the key and the
// value each after its length, and the FNV-1a hash of all of that. Numbers are
// 8 bytes, little-endian.
func encodeEntry(key, value []byte) []byte {
	out := []byte(cacheMagic)
	out = binary.LittleEndian.AppendUint64(out, uint64(len(key)))
	out = append(out, key...)
	out = binary.LittleEndian.AppendUint64(out, uint64(len(value)))
	out = append(out, value...)
	h := fnv.New64a()
	h.Write(out)
	return binary.LittleEndian.AppendUint64(out, h.Sum64())
}

// decodeEntry returns the key and the value of an entry, and whether it is
// whole.
func decodeEntry(data []byte) (key, value []byte, ok bool) {
	if len(data) < len(cacheMagic)+24 || string(data[:len(cacheMagic)]) != cacheMagic {
		return nil, nil, false
	}
	body, sum := data[:len(data)-8], binary.LittleEndian.Uint64(data[len(data)-8:])
	h := fnv.New64a()
	h.Write(body)
	if h.Sum64() != sum {
		return nil, nil, false
	}
	rest := body[len(cacheMagic):]
	key, rest, ok = cut(rest)
	if ok {
		value, rest, ok = cut(rest)
	}
	return key, value, ok && len(rest) == 0
}

// cut returns the bytes after a length at the start of data, and the rest.
func cut(data []byte) (part, rest []byte, ok bool) {
	if len(data) < 8 {
		return nil, nil, false
	}
	n := binary.LittleEndian.Uint64(data)
	if n > uint64(len(data)-8) {
		return nil, nil, false
	}
	return data[8 : 8+n], data[8+n:], true
}
