package blockchain

type Blockchain struct {
	Blocks []*Block // Blocks represents the slice of pointers to Block, maintaining the sequence of blocks in the blockchain.
}

func InitBlockChain() *Blockchain {
	return &Blockchain{Blocks: []*Block{Genesis()}}
}

func (chain *Blockchain) AddBlock(data string) {
	prevBlock := chain.Blocks[len(chain.Blocks)-1]

	newBlock := CreateBlock(data, prevBlock.Hash)
	chain.Blocks = append(chain.Blocks, newBlock)
}
