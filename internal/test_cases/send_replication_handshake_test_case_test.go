package test_cases

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildEmptyRDB(version string) []byte {
	var buf bytes.Buffer
	buf.WriteString("REDIS")
	buf.WriteString(version)
	// AUX field: redis-ver = 8.12.2
	buf.WriteByte(0xfa)
	buf.WriteByte(0x09)
	buf.WriteString("redis-ver")
	buf.WriteByte(0x06)
	buf.WriteString("8.12.2")
	// EOF + 8-byte checksum
	buf.WriteByte(0xff)
	buf.Write([]byte{0x56, 0xd1, 0x37, 0x72, 0x71, 0x4c, 0xf4, 0x19})
	return buf.Bytes()
}

func TestValidateRDBFile(t *testing.T) {
	t.Run("accepts supported versions", func(t *testing.T) {
		for _, ver := range []string{"0009", "0011", "0012", "0013", "0014", "0015", "0017"} {
			rdb := buildEmptyRDB(ver)
			original := append([]byte(nil), rdb...)

			err := validateRDBFile(rdb)
			require.NoError(t, err, "expected version %s to be valid", ver)
			assert.Equal(t, original, rdb, "validateRDBFile must not mutate caller buffer")
		}
	})

	t.Run("rejects unsupported versions and invalid headers", func(t *testing.T) {
		cases := []struct {
			name string
			data []byte
		}{
			{name: "version 0", data: buildEmptyRDB("0000")},
			{name: "version 18", data: buildEmptyRDB("0018")},
			{name: "signed version", data: buildEmptyRDB("+013")},
			{name: "non-numeric version", data: buildEmptyRDB("abcd")},
			{name: "wrong magic", data: []byte("NOTRD0017\xff00000000")},
			{name: "truncated v17 without EOF", data: []byte("REDIS0017\xfa\x09redis-ver\x068.12.2")},
			{name: "empty", data: nil},
		}

		for _, tc := range cases {
			err := validateRDBFile(tc.data)
			assert.Error(t, err, "expected case %q to fail", tc.name)
		}
	})
}
