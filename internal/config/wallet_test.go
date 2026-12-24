package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// walletHeader returns the start of a cwallet.sso: the magic, the version,
// the size of the header and the kind of its password.
func walletHeader(size uint32, kind byte) []byte {
	b := []byte{161, 248, 78, 54}
	b = binary.BigEndian.AppendUint32(b, 6)
	b = binary.BigEndian.AppendUint32(b, size)
	return append(b, kind)
}

// TestTruncatedWallet reads wallets that are cut short or name a wrong
// length, which made the reader panic. It is the fault that
// sijms/go-ora#819 names.
func TestTruncatedWallet(t *testing.T) {
	aesWallet := append(walletHeader(33, 6), make([]byte, 32)...)
	desWallet := append(walletHeader(65, 0x35), strings.Repeat("0", 64)...)
	tests := []struct {
		name string
		data []byte
	}{
		{"no kind of password", walletHeader(33, 6)[:12]},
		{"no AES key", walletHeader(33, 6)},
		{"half an AES password", aesWallet[:len(aesWallet)-8]},
		{"a size below the key", append(walletHeader(3, 6), make([]byte, 32)...)},
		{"an AES password that is not whole blocks", append(walletHeader(24, 6), make([]byte, 32)...)},
		{"a size of 4 GiB", append(walletHeader(0xFFFFFFFF, 6), make([]byte, 32)...)},
		{"no DES key", walletHeader(65, 0x35)},
		{"half a DES password", desWallet[:len(desWallet)-8]},
		{"no PKCS #12 after an AES password", aesWallet},
		{"no PKCS #12 after a DES password", desWallet},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewWalletFromReader(bytes.NewReader(test.data)); err == nil {
				t.Error("got no error")
			}
		})
	}
}

// TestWalletCredentialsMalformed reads the decrypted part of a wallet that
// is empty, or that numbers a credential outside the range that a wallet
// holds.
func TestWalletCredentialsMalformed(t *testing.T) {
	for _, data := range [][]byte{nil, {0x30}, {0x30, 130}, {0x30, 130, 1}} {
		if err := new(Wallet).readCredentials(data); err == nil {
			t.Errorf("% x: got no error", data)
		}
	}
	for _, id := range []string{"0", "4000000000"} {
		if err := new(Wallet).readCredentials(credentialBag(t, "oracle.security.client.username"+id)); err == nil {
			t.Errorf("credential %s: got no error", id)
		}
	}
	w := new(Wallet)
	if err := w.readCredentials(credentialBag(t, "oracle.security.client.username2")); err != nil {
		t.Fatal(err)
	}
	if len(w.credentials) != 2 || w.credentials[1].username != "scott" {
		t.Errorf("got %+v", w.credentials)
	}
}

// credentialBag returns the decrypted part of a wallet that holds the
// user name scott under id.
func credentialBag(t *testing.T, id string) []byte {
	t.Helper()
	tlv := func(tag byte, parts ...[]byte) []byte {
		body := bytes.Join(parts, nil)
		if len(body) > 127 {
			t.Fatalf("a body of %d bytes needs a long length", len(body))
		}
		return append([]byte{tag, byte(len(body))}, body...)
	}
	oid := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return tlv(6, b)
	}
	cred := tlv(0x30, tlv(0x0C, []byte(id)), tlv(0x0C, []byte("scott")))
	secret := tlv(0x30, oid("2a864886f70d01100c0c"), tlv(0xA0, cred))
	return tlv(0x30, tlv(0x30, oid("2a864886f70d010c0a0105"), tlv(0xA0, secret)))
}

// TestWalletPassword opens ewallet.p12 files that OpenSSL wrote, whose
// certificate is encrypted with PBE-SHA1-3DES. A password of 31 characters
// fills one block of the key derivation of PKCS #12, and one of 40 characters
// needs two.
func TestWalletPassword(t *testing.T) {
	for _, test := range []struct {
		file string
		n    int
	}{
		{"password8.p12", 8},
		{"password31.p12", 31},
		{"password40.p12", 40},
	} {
		data, err := os.ReadFile(filepath.Join("testdata", "wallet", test.file))
		if err != nil {
			t.Fatal(err)
		}
		w := &Wallet{password: bytes.Repeat([]byte("a"), test.n)}
		if err := w.readPKCS12(data); err != nil {
			t.Errorf("%s: %v", test.file, err)
			continue
		}
		if len(w.Certificates) != 1 {
			t.Errorf("%s: got %d certificates, want 1", test.file, len(w.Certificates))
		}
	}
}

// TestWalletEmptySalt derives a key with no salt, which panicked.
func TestWalletEmptySalt(t *testing.T) {
	algo := &shaWithTripleDESCBC{defaultAlgorithm{password: []byte("a"), iteration: 1}}
	if err := algo.create(); err != nil {
		t.Error(err)
	}
}

// TestDecryptMalformed decrypts input that is not whole blocks, and with an
// initialization vector of a wrong length, which made the cipher panic.
func TestDecryptMalformed(t *testing.T) {
	for _, test := range []struct {
		name      string
		iv, input int
	}{
		{"no input", 16, 0},
		{"half a block", 16, 8},
		{"a short vector", 8, 16},
	} {
		algo := &pbkdf2{
			defaultAlgorithm: defaultAlgorithm{password: []byte("a"), iv: make([]byte, test.iv), iteration: 1},
			hash:             sha256.New,
			keyLen:           32,
		}
		if err := algo.create(); err != nil {
			t.Fatal(err)
		}
		if _, err := decrypt(algo, make([]byte, test.input)); err == nil {
			t.Errorf("%s: got no error", test.name)
		}
	}
}
