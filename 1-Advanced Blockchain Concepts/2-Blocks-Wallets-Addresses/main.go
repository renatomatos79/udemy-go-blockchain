package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type Block struct {
	Timestamp    int64
	Transactions []string
	PrevHash     string
	Hash         string
}

func calculateHash(b Block) string {
	record := fmt.Sprintf("%d%s%s", b.Timestamp, b.Transactions, b.PrevHash)
	h := sha256.Sum256([]byte(record))
	return hex.EncodeToString(h[:])
}

func newBlock(txs []string, prevHash string) Block {
	block := Block{
		Timestamp:    time.Now().Unix(),
		Transactions: txs,
		PrevHash:     prevHash,
	}
	block.Hash = calculateHash(block)
	return block
}

func main() {
	genesis := newBlock([]string{"first transaction"}, "")
	next := newBlock([]string{"second transaction"}, genesis.Hash)

	fmt.Println("Genesis Block:", genesis)
	fmt.Println("Next Block:", next)
}
