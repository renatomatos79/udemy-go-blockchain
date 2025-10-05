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

type Blockchain struct {
	Blocks []Block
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

func newBlockchain() *Blockchain {
	return &Blockchain{[]Block{newBlock([]string{"Genesis"}, "")}}
}

func (bc *Blockchain) addBlock(transactions []string) {
	prevBlock := bc.Blocks[len(bc.Blocks)-1]
	newB := newBlock(transactions, prevBlock.Hash)
	bc.Blocks = append(bc.Blocks, newB)
}

func main() {
	bc := newBlockchain()
	bc.addBlock([]string{"Renato sent 1 BTC to Alice"})
	bc.addBlock([]string{"Alice sent 0.5 BTC to Bob"})

	for _, block := range bc.Blocks {
		fmt.Printf("Block Hash: %s\nPrev Hash: %s\n\n", block.Hash, block.PrevHash)
	}
}
