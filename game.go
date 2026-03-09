package main

import (
	"math/rand"
	"time"
)

type Card struct {
	Name  string
	Value int
}

type Hand struct {
	Cards []Card
	Score int
}

type Game struct {
	Player     Hand
	Dealer     Hand
	GameOver   bool
	PlayerTurn bool
	Message    string
	Winner     string
}

func NewGame() *Game {
	rand.Seed(time.Now().UnixNano())
	return &Game{
		PlayerTurn: true,
		GameOver:   false,
	}
}

// создает новую колоду и возвращает ее
func newDeck() []Card {
	ranks := []string{"2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"}
	var deck []Card

	for _, r := range ranks {
		// 4 карты каждого номинала
		for i := 0; i < 4; i++ {
			value := 0
			switch r {
			case "J":
				value = 3
			case "Q":
				value = 4
			case "K":
				value = 5
			case "A":
				value = 11
			default:
				// для 2-10
				if r == "10" {
					value = 10
				} else {
					// конвертируем символ в число
					for _, ch := range r {
						value = int(ch - '0')
					}
				}
			}
			deck = append(deck, Card{Name: r, Value: value})
		}
	}

	// перемешиваем
	for i := range deck {
		j := rand.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}

	return deck
}

func (g *Game) Start() {
	// создаем новую колоду для каждой игры
	deck := newDeck()

	// очищаем руки
	g.Player = Hand{}
	g.Dealer = Hand{}
	g.GameOver = false
	g.PlayerTurn = true
	g.Message = "твой ход"
	g.Winner = ""

	// раздаем по 2 карты
	g.Player.Cards = append(g.Player.Cards, deck[0], deck[1])
	g.Dealer.Cards = append(g.Dealer.Cards, deck[2], deck[3])

	// считаем очки
	g.Player.Score = g.countScore(g.Player.Cards)
	g.Dealer.Score = g.countScore(g.Dealer.Cards)

	// если у игрока сразу 21
	if g.Player.Score == 21 {
		g.PlayerTurn = false
		g.dealerPlay(deck[4:]) // передаем оставшиеся карты
	}
}

func (g *Game) countScore(hand []Card) int {
	score := 0
	aces := 0

	for _, c := range hand {
		score += c.Value
		if c.Name == "A" {
			aces++
		}
	}

	// если перебор и есть тузы - уменьшаем
	for score > 21 && aces > 0 {
		score -= 10
		aces--
	}

	return score
}

func (g *Game) PlayerTake() {
	if !g.PlayerTurn || g.GameOver {
		return
	}

	// создаем новую колоду и берем из нее карту
	deck := newDeck()

	g.Player.Cards = append(g.Player.Cards, deck[0])
	g.Player.Score = g.countScore(g.Player.Cards)

	if g.Player.Score > 21 {
		g.GameOver = true
		g.Winner = "dealer"
		g.Message = "перебор, дилер выиграл"
		g.PlayerTurn = false
	}
}

func (g *Game) PlayerStop() {
	if !g.PlayerTurn || g.GameOver {
		return
	}

	g.PlayerTurn = false
	g.Message = "ход дилера"

	// создаем новую колоду для дилера
	deck := newDeck()
	g.dealerPlay(deck)
}

func (g *Game) dealerPlay(deck []Card) {
	cardIndex := 0

	// дилер берет пока меньше 17
	for {
		currentScore := g.countScore(g.Dealer.Cards)
		if currentScore >= 17 {
			break
		}
		if cardIndex >= len(deck) {
			// если карты кончились - создаем новую колоду
			deck = newDeck()
			cardIndex = 0
		}
		g.Dealer.Cards = append(g.Dealer.Cards, deck[cardIndex])
		cardIndex++
	}

	g.Dealer.Score = g.countScore(g.Dealer.Cards)
	g.GameOver = true

	// определяем победителя
	playerScore := g.Player.Score
	dealerScore := g.Dealer.Score

	switch {
	case playerScore > 21:
		g.Winner = "dealer"
		g.Message = "дилер выиграл"
	case dealerScore > 21:
		g.Winner = "player"
		g.Message = "ты выиграл"
	case playerScore > dealerScore:
		g.Winner = "player"
		g.Message = "ты выиграл"
	case dealerScore > playerScore:
		g.Winner = "dealer"
		g.Message = "дилер выиграл"
	default:
		g.Winner = "draw"
		g.Message = "ничья"
	}
}

func (g *Game) GetState() map[string]interface{} {
	state := map[string]interface{}{
		"player_cards": g.Player.Cards,
		"player_score": g.Player.Score,
		"dealer_cards": g.Dealer.Cards,
		"dealer_score": g.Dealer.Score,
		"game_over":    g.GameOver,
		"player_turn":  g.PlayerTurn,
		"message":      g.Message,
		"winner":       g.Winner,
	}

	// если игра не закончена - скрываем первую карту дилера
	if !g.GameOver && g.PlayerTurn {
		hiddenCards := []Card{{Name: "?", Value: 0}}
		if len(g.Dealer.Cards) > 1 {
			hiddenCards = append(hiddenCards, g.Dealer.Cards[1:]...)
		}
		state["dealer_cards"] = hiddenCards
		state["dealer_score"] = 0
	}

	return state
}
