package main

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
)

func addFileToBow(filePath string, bow map[string]int) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	tokens := strings.Fields(string(content))
	for _, token := range tokens {
		bow[strings.ToUpper(token)]++
	}
	return nil
}

func totalWords(bow map[string]int) int {
	total := 0
	for _, count := range bow {
		total += count
	}
	return total
}

func classify(emailBow map[string]int, spamBow, hamBow map[string]int,
	spamTotal, hamTotal int, vocabSize int) (isSpam bool, spamLogProb, hamLogProb float64) {

	spamPrior := math.Log(0.5)
	hamPrior := math.Log(0.5)

	spamLogProb = spamPrior
	hamLogProb = hamPrior

	for token, count := range emailBow {
		// P(token|spam) = (spamBow[token] + 1) / (spamTotal + vocabSize)
		pTokenGivenSpam := float64(spamBow[token]+1) / float64(spamTotal+vocabSize)
		// P(token|ham)  = (hamBow[token] + 1) / (hamTotal + vocabSize)
		pTokenGivenHam := float64(hamBow[token]+1) / float64(hamTotal+vocabSize)

		// 累加对数概率（词出现 count 次就加 count 次）
		spamLogProb += float64(count) * math.Log(pTokenGivenSpam)
		hamLogProb += float64(count) * math.Log(pTokenGivenHam)
	}

	return spamLogProb > hamLogProb, spamLogProb, hamLogProb
}

func main() {
	spamBow := map[string]int{}
	hamBow := map[string]int{}

	err := filepath.WalkDir("./enron1/spam/", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		return addFileToBow(path, spamBow)
	})
	if err != nil {
		panic(err)
	}

	err = filepath.WalkDir("./enron1/ham/", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		return addFileToBow(path, hamBow)
	})
	if err != nil {
		panic(err)
	}

	spamTotal := totalWords(spamBow)
	hamTotal := totalWords(hamBow)

	allVocab := map[string]bool{}
	for token := range spamBow {
		allVocab[token] = true
	}
	for token := range hamBow {
		allVocab[token] = true
	}
	vocabSize := len(allVocab)

	fmt.Printf("spam mail total = %v, ham mail total = %v, vovab size = %v\n",
		spamTotal, hamTotal, vocabSize)

	emailBow := map[string]int{}
	testFile := "./enron1/spam/0006.2003-12-18.GP.spam.txt"
	err = addFileToBow(testFile, emailBow)
	if err != nil {
		panic(err)
	}

	isSpam, spamLogProb, hamLogProb := classify(emailBow, spamBow, hamBow, spamTotal, hamTotal, vocabSize)

	fmt.Printf("test mail: %v\n", testFile)
	fmt.Printf("log P(spam|email) = %v\n", spamLogProb)
	fmt.Printf("log P(ham|email)  = %v\n", hamLogProb)

	if isSpam {
		fmt.Println("\nclassify result: SPAM")
	} else {
		fmt.Println("\nclassify result: HAM")
	}

	fmt.Println("\n---")
	spamEmailBow := map[string]int{}
	spamTestFile := "./enron1/spam/0104.2003-12-29.GP.spam.txt"
	err = addFileToBow(spamTestFile, spamEmailBow)
	if err != nil {
		panic(err)
	}

	isSpam2, spamLogProb2, hamLogProb2 := classify(spamEmailBow, spamBow, hamBow, spamTotal, hamTotal, vocabSize)

	fmt.Printf("test mail: %v\n", spamTestFile)
	fmt.Printf("log P(spam|email) = %v\n", spamLogProb2)
	fmt.Printf("log P(ham|email)  = %v\n", hamLogProb2)

	if isSpam2 {
		fmt.Println("\n classify result: SPAM")
	} else {
		fmt.Println("\n classify result: HAM")
	}
}
