// Substitui golang.org/x/crypto/openpgp (descontinuado, GO-2026-5932). O Cosmos SDK só usa o pacote armor.
module golang.org/x/crypto/openpgp

go 1.25.0

require github.com/ProtonMail/go-crypto v1.5.2
