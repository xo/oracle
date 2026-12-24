package config

import (
	"bytes"
	"crypto"
	"crypto/cipher"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"unicode/utf16"
)

var (
	oidDataContentType          = asn1.ObjectIdentifier([]int{1, 2, 840, 113549, 1, 7, 1})
	oidEncryptedDataContentType = asn1.ObjectIdentifier([]int{1, 2, 840, 113549, 1, 7, 6})

	oidPBKDF2         = asn1.ObjectIdentifier([]int{1, 2, 840, 113549, 1, 5, 12})
	oidHmacWithSHA1   = asn1.ObjectIdentifier([]int{1, 2, 840, 113549, 2, 7})
	oidHmacWithSHA256 = asn1.ObjectIdentifier([]int{1, 2, 840, 113549, 2, 9})
	oidAES128CBC      = asn1.ObjectIdentifier([]int{2, 16, 840, 1, 101, 3, 4, 1, 2})
	oidAES192CBC      = asn1.ObjectIdentifier([]int{2, 16, 840, 1, 101, 3, 4, 1, 22})
	oidAES256CBC      = asn1.ObjectIdentifier([]int{2, 16, 840, 1, 101, 3, 4, 1, 42})
)

// fillWithRepeats repeats input up to the next multiple of v bytes, as PKCS #12
// does for a salt and a password. An empty input stays empty. go-ora added a
// block to an input that was a multiple already, so a password of 31
// characters gave a wrong key.
func fillWithRepeats(input []byte, v int) []byte {
	size := (len(input) + v - 1) / v * v
	output := make([]byte, 0, size)
	for len(output) < size {
		output = append(output, input[:min(len(input), size-len(output))]...)
	}
	return output
}

// addToBlocks adds b and 1 to each block of input, as big endian numbers of
// the length of b, as PKCS #12 does between two rounds of a derivation. go-ora
// did so for the first block alone, so a password over 31 characters gave a
// wrong key.
func addToBlocks(input, b []byte) {
	for ; len(input) >= len(b); input = input[len(b):] {
		carry := 1
		for i := len(b) - 1; i >= 0; i-- {
			carry += int(input[i]) + int(b[i])
			input[i] = uint8(carry)
			carry >>= 8
		}
	}
}

func convertToBigEndianUtf16(input []byte) []byte {
	temp := utf16.Encode([]rune(string(input)))
	output := make([]byte, 0, (len(temp)*2)+2)
	for x := range temp {
		tempByte := []byte{0, 0}
		binary.BigEndian.PutUint16(tempByte, temp[x])
		output = append(output, tempByte...)
	}
	output = append(output, 0, 0)
	return output
}

func produceHash(buff1, buff2, buff3 []byte, iter int) []byte {
	hash := crypto.SHA1.New()
	hash.Write(buff1)
	hash.Write(buff2)
	hash.Write(buff3)
	result := hash.Sum(nil)
	for x := 0; x < iter-1; x++ {
		hash.Reset()
		hash.Write(result)
		result = hash.Sum(nil)
	}
	return result
}

func decrypt(algo walletAlgorithm, input []byte) ([]byte, error) {
	blk := algo.getBlock()
	iv := algo.getIV()
	if len(iv) != blk.BlockSize() {
		return nil, errors.New("invalid Wallet: wrong length of the initialization vector")
	}
	if len(input) == 0 || len(input)%blk.BlockSize() != 0 {
		return nil, errors.New("invalid Wallet: the encrypted data is not whole blocks")
	}
	cbc := cipher.NewCBCDecrypter(blk, iv)
	output := make([]byte, len(input))
	cbc.CryptBlocks(output, input)
	// remove padding
	if int(output[len(output)-1]) <= blk.BlockSize() {
		num := int(output[len(output)-1])
		padding := bytes.Repeat([]byte{uint8(num)}, num)
		if bytes.Equal(output[len(output)-num:], padding) {
			output = output[:len(output)-num]
		}
	}
	return output, nil
}
