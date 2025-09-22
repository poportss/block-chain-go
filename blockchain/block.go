package blockchain

import (
	"bytes"
	"encoding/gob"
)

type Block struct {
	Hash     []byte // Hash represents the unique identifier for the current block in the blockchain.
	Data     []byte // Data contains the contents or payload of the current block in the blockchain.
	PrevHash []byte // PrevHash stores the hash of the previous block, linking the current block to it in the blockchain.
	Nonce    int
}

func CreateBlock(data string, prevHash []byte) *Block {

	block := &Block{
		Hash:     []byte{},
		Data:     []byte(data),
		PrevHash: prevHash,
		Nonce:    0,
	}

	pow := NewProofOfWork(block)

	nonce, hash := pow.Run()

	block.Hash = hash[:]
	block.Nonce = nonce

	return block
}

func (chain *Blockchain) CreateGenesisBlock(data string) {
	prevBlock := chain.Blocks[len(chain.Blocks)-1]

	newBlock := CreateBlock(data, prevBlock.Hash)
	chain.Blocks = append(chain.Blocks, newBlock)
}

func Genesis() *Block {
	return CreateBlock("Genesis Block", []byte{})
}

func (block *Block) Serialize() []byte {
	var result bytes.Buffer

	encoder := gob.NewEncoder(&result)

	err := encoder.Encode(block)
	Handle(err)

	return result.Bytes()
}

func Deserialize(data []byte) *Block {
	var block Block

	decoder := gob.NewDecoder(bytes.NewReader(data))

	err := decoder.Decode(&block)
	Handle(err)

	return &block
}

func Handle(err error) {
	if err != nil {
		panic(err)
	}
}
