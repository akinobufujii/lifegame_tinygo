package main

import (
	"math/rand/v2"
)

const MaxGeneration int = 2

type Cells [][]bool

type LifeGame struct {
	width, height          int
	cells                  [MaxGeneration]Cells // 現世代/次世代
	currentGenerationIndex int
}

func NewLifeGame(width, height int) (*LifeGame, error) {
	lifeGame := &LifeGame{width: width, height: height}

	for i := range lifeGame.cells {
		lifeGame.cells[i] = make([][]bool, height)

		for j := range lifeGame.cells[i] {
			lifeGame.cells[i][j] = make([]bool, width)
		}
	}

	return lifeGame, nil
}

func (p *LifeGame) Update() {
	nextGenerationIndex := (p.currentGenerationIndex + 1) % MaxGeneration
	// 誕生
	// 死んでいるセルに隣接する生きたセルがちょうど3つあれば、次の世代が誕生する。
	// 生存
	// 生きているセルに隣接する生きたセルが2つか3つならば、次の世代でも生存する。
	// 過疎
	// 生きているセルに隣接する生きたセルが1つ以下ならば、過疎により死滅する。
	// 過密
	// 生きているセルに隣接する生きたセルが4つ以上ならば、過密により死滅する。
	p.currentGenerationIndex = nextGenerationIndex
}

func (p *LifeGame) InitRandom() {
	cells := p.cells[p.currentGenerationIndex]

	for h := range cells {
		for w := range cells[h] {
			value := rand.IntN(100) % 2
			if value == 0 {
				cells[h][w] = false
			} else {
				cells[h][w] = true
			}
		}
	}
}

func (p *LifeGame) GetCells() Cells {
	return p.cells[p.currentGenerationIndex]
}
