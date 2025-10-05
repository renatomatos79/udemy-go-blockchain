package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
)

func main() {
	msg := "Send 10 coins to Renato"

	// Generate keys
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	pub := priv.PublicKey

	// Sign message
	hash := sha256.Sum256([]byte(msg))
	r, s, _ := ecdsa.Sign(rand.Reader, priv, hash[:])

	// Verify signature
	valid := ecdsa.Verify(&pub, hash[:], r, s)

	fmt.Println("Message:", msg)
	fmt.Println("Is Signature valid?", valid)
}
