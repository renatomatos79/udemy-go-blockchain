package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func main() {
	// Generate ECDSA private and public key pair
	privateKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	publicKey := append(privateKey.PublicKey.X.Bytes(), privateKey.PublicKey.Y.Bytes()...)

	// Derive address (hash of public key)
	hash := sha256.Sum256(publicKey)
	address := hex.EncodeToString(hash[:])

	fmt.Println("Private Key:", hex.EncodeToString(privateKey.D.Bytes()))
	fmt.Println("Public Key:", hex.EncodeToString(publicKey))
	fmt.Println("Wallet Address:", address)
}
