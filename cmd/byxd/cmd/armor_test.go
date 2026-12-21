package cmd_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/cosmos/cosmos-sdk/crypto"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/stretchr/testify/require"
)

// O formato de exportação continua o mesmo sem a biblioteca openpgp descontinuada.
func TestKeyArmorWithoutDeprecatedOpenPGP(t *testing.T) {
	key := secp256k1.GenPrivKey()
	text := crypto.EncryptArmorPrivKey(key, "passphrase", "secp256k1")
	back, algo, err := crypto.UnarmorDecryptPrivKey(text, "passphrase")
	require.NoError(t, err)
	require.Equal(t, "secp256k1", algo)
	require.True(t, key.Equals(back))

	// Chave pública não tem cifra que denuncie erro: a soma de verificação precisa continuar valendo.
	pub := crypto.ArmorPubKeyBytes(key.PubKey().Bytes(), "secp256k1")
	bz, _, err := crypto.UnarmorPubKeyBytes(pub)
	require.NoError(t, err)
	require.Equal(t, key.PubKey().Bytes(), bz)
	line := strings.Split(pub, "\n")
	for i, l := range line {
		if len(l) > 20 && !strings.Contains(l, "-----") && !strings.Contains(l, ":") {
			swap := byte('A')
			if l[5] == 'A' {
				swap = 'B'
			}
			line[i] = l[:5] + string(swap) + l[6:]
		}
	}
	require.NotEqual(t, pub, strings.Join(line, "\n"))
	_, _, err = crypto.UnarmorPubKeyBytes(strings.Join(line, "\n"))
	require.Error(t, err)

	_, _, err = crypto.UnarmorDecryptPrivKey(text, "wrong")
	require.Error(t, err)
	for n, bad := range []string{"", "x", text[:len(text)/2], strings.Repeat("A", 1<<20), strings.Replace(text, "salt: ", "salt: 00", 1)} {
		_, _, err = crypto.UnarmorDecryptPrivKey(bad, "passphrase")
		require.Error(t, err, "case %d", n)
	}
}

// Só o pacote armor pode existir no programa: o resto do openpgp não é compilado.
func TestNoOpenPGPCryptographyLinked(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "../").Output()
	require.NoError(t, err)
	for _, p := range strings.Fields(string(out)) {
		if strings.Contains(p, "openpgp") {
			require.Regexp(t, `openpgp/(armor|errors)$`, p)
		}
	}
}
