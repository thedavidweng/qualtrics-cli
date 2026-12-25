package qsf

import (
	"math/rand/v2"
)

const alphaNum = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randID(prefix string) string {
	const length = 15
	b := make([]byte, len(prefix)+length)
	copy(b, prefix)
	for i := len(prefix); i < len(b); i++ {
		b[i] = alphaNum[rand.IntN(len(alphaNum))]
	}
	return string(b)
}

type questionTriple struct {
	qidNum            int
	qid               string
	question          *QuestionSpec
	blockDisplayLogic *LogicCondition
}

type blockData struct {
	id          string
	name        string
	blockType   string
	elements    []map[string]any
	branchLogic *LogicCondition
	loopFrom    string
}
