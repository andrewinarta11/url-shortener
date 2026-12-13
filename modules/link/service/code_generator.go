package service

import (
	"crypto/rand"
	"math/big"
)

const (
	codeLength   = 8
	codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
)

type CodeGenerator interface {
	Generate() (string, error)
}

type SecureCodeGenerator struct{}

func NewCodeGenerator() *SecureCodeGenerator {
	return &SecureCodeGenerator{}
}

func (g *SecureCodeGenerator) Generate() (string, error) {
	code := make([]byte, codeLength)
	max := big.NewInt(int64(len(codeAlphabet)))

	for i := range code {
		index, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}

		code[i] = codeAlphabet[index.Int64()]
	}

	return string(code), nil
}
