package main

import (
	"fmt"
	"strconv"

	"github.com/poportss/blockchaingo/blockchain"
)

func main() {
	chain := blockchain.InitBlockChain()

	chain.CreateGenesisBlock("First Block after Genesis")
	chain.CreateGenesisBlock("Second Block after Genesis")
	chain.CreateGenesisBlock("Third Block after Genesis")

	for _, block := range chain.Blocks {

		pow := blockchain.NewProofOfWork(block)
		fmt.Println("========================")
		fmt.Printf("PrevHash: %x \n", block.PrevHash)
		fmt.Printf("Data: %s \n", block.Data)
		fmt.Printf("PrevHash: %x \n", block.Hash)
		fmt.Println("Running Proof of Work...")
		fmt.Printf("Pow: %s \n\n", strconv.FormatBool(pow.Validate()))

		pow.Run()
	}
}
