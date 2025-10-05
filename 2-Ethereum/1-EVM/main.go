package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const rpcURL = "https://eth-sepolia.g.alchemy.com/v2/YOUR_KEY" // or any Sepolia RPC

// Minimal ERC20 ABI fragment for read-only calls:
const erc20ABI = `[{"constant":true,"inputs":[],"name":"name","outputs":[{"name":"","type":"string"}],"stateMutability":"view","type":"function"}]`

func main() {
	ctx := context.Background()
	cli, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		log.Fatal(err)
	}

	contract := common.HexToAddress("0xYourTokenOnSepolia")
	parsed, _ := abi.JSON(strings.NewReader(erc20ABI))
	c := bind.NewBoundContract(contract, parsed, cli, nil, nil)

	var name string
	if err := c.Call(&bind.CallOpts{Context: ctx}, &name, "name"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Token name:", name)
	_ = big.NewInt(0) // keep big imported in snippet
}
