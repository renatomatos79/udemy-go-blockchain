package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Hash function
func hash(data string) string {
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}

// Simple Merkle Tree builder
func merkleRoot(transactions []string) string {
	if len(transactions) == 0 {
		return ""
	}

	// If only one transaction, return its hash
	if len(transactions) == 1 {
		return hash(transactions[0])
	}

	var newLevel []string
	for i := 0; i < len(transactions); i += 2 {
		if i+1 == len(transactions) {
			transactions = append(transactions, transactions[i]) // duplicate if odd
		}
		combined := transactions[i] + transactions[i+1]
		newLevel = append(newLevel, hash(combined))
	}
	return merkleRoot(newLevel)
}

func main() {
	txs := []string{"tx1", "tx2", "tx3", "tx4"}
	fmt.Println("Merkle Root:", merkleRoot(txs))
}
