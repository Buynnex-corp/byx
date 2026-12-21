package types

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"testing"

	"github.com/cosmos/gogoproto/proto"
	"github.com/cosmos/gogoproto/protoc-gen-gogo/descriptor"
	"github.com/stretchr/testify/require"
)

func TestMerchantV1DescriptorPreserved(t *testing.T) {
	baseline, err := os.ReadFile("testdata/merchant_v1_descriptor.pb")
	require.NoError(t, err)
	var old descriptor.FileDescriptorSet
	require.NoError(t, proto.Unmarshal(baseline, &old))
	require.Len(t, old.File, 1)
	raw, _ := (&MsgCreateMerchant{}).Descriptor()
	reader, err := gzip.NewReader(bytes.NewReader(raw))
	require.NoError(t, err)
	defer reader.Close()
	wire, err := io.ReadAll(reader)
	require.NoError(t, err)
	var current descriptor.FileDescriptorProto
	require.NoError(t, proto.Unmarshal(wire, &current))
	for _, name := range []string{"MsgCreateMerchant", "MsgCreateMerchantResponse"} {
		var expected, actual *descriptor.DescriptorProto
		for _, m := range old.File[0].MessageType {
			if m.GetName() == name {
				expected = m
			}
		}
		for _, m := range current.MessageType {
			if m.GetName() == name {
				actual = m
			}
		}
		require.NotNil(t, expected)
		require.NotNil(t, actual)
		require.True(t, proto.Equal(expected, actual), name)
	}
	require.Equal(t, "byx.lojas.v1.MsgCreateMerchant", proto.MessageName(&MsgCreateMerchant{}))
	var expected, actual *descriptor.MethodDescriptorProto
	for _, m := range old.File[0].Service[0].Method {
		if m.GetName() == "CreateMerchant" {
			expected = m
		}
	}
	for _, m := range current.Service[0].Method {
		if m.GetName() == "CreateMerchant" {
			actual = m
		}
	}
	require.NotNil(t, expected)
	require.NotNil(t, actual)
	require.True(t, proto.Equal(expected, actual))
}

func TestMerchantRequestTokenBounds(t *testing.T) {
	for _, id := range []string{"", " ", " leading", "trailing ", "tab\t", "utf8-é", "with/slash", string(bytes.Repeat([]byte{'a'}, 129))} {
		require.False(t, ValidMerchantRequestID(id), "%q", id)
	}
	for _, id := range []string{"a", "01234567-89ab-cdef-0123-456789abcdef", "Opaque_TOKEN:V2.1", string(bytes.Repeat([]byte{'a'}, 128))} {
		require.True(t, ValidMerchantRequestID(id))
	}
}
