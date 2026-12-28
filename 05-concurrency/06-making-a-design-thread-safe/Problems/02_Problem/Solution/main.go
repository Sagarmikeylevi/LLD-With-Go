package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
)

type ScoreBoard struct {
	mu     sync.RWMutex
	scores map[string]int
}

func NewScoreBoard() *ScoreBoard {
	return &ScoreBoard{
		scores: make(map[string]int),
	}
}

func (s *ScoreBoard) SetScore(player string, score int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scores[player] = score
}

func (s *ScoreBoard) GetScore(player string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	score, ok := s.scores[player]
	return score, ok
}

func (s *ScoreBoard) TopN(n int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if n > len(s.scores) {
		n = len(s.scores)
	}

	type kv struct {
		Key   string
		Value int
	}

	pairs := make([]kv, 0, len(s.scores))

	for k, v := range s.scores {
		pairs = append(pairs, kv{Key: k, Value: v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Value > pairs[j].Value
	})

	topPlayers := make([]string, 0, n)
	for i := 0; i < n; i++ {
		topPlayers = append(topPlayers, pairs[i].Key)
	}

	return topPlayers
}

var randomPlayers = []string{
	"Alice", "Bob", "Charlie", "Diana", "Ethan",
}

var randomScores = []int{7, 3, 9, 5, 10}

func main() {
	scoreBoard := NewScoreBoard()
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			scoreBoard.SetScore(randomPlayers[index], randomScores[index])
		}(i)
	}

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			playerIndex := rand.Intn(5)
			scoreBoard.GetScore(randomPlayers[playerIndex])
		}()
	}

	wg.Wait()
	fmt.Println(scoreBoard.TopN(3))
}
