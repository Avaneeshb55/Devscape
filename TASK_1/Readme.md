# Blackjack — Terminal Game in Go

A terminal-based Blackjack game written in Go where a single player competes against a dealer controlled by the program.

---

## How to Run

**Requirements:** Go installed on your machine (version 1.18 or above recommended).

```bash
go run Blackjack.go
```

Or build and run:

```bash
go build -o Blackjack.exe Blackjack.go
./blackjack
```

---

## How to Play

1. At the start of each round, you and the dealer are each dealt **two cards**.
2. Your cards are shown fully. The dealer shows only the **first card** — the second is hidden.
3. Your current total is displayed.
4. You are then asked: **Hit or Stand?**

### Your Options

| Input | Action |
|-------|--------|
| `h` or `hit` | Draw another card from the deck |
| `s` or `stand` | End your turn and let the dealer play |

---

## Game Rules

### Card Values
| Card | Value |
|------|-------|
| 2 – 10 | Face value |
| Jack, Queen, King | 10 |
| Ace | 11, or 1 if 11 would cause a bust |

### Winning Conditions
- **You win** if your total is closer to 21 than the dealer's without exceeding it.
- **Dealer wins** if the dealer's total is closer to 21, or if you bust (go over 21).
- **Tie** if both totals are equal.

### Blackjack
- If you are dealt exactly 21 with your first two cards, that is a **Blackjack**.
- The dealer then plays out their hand.
- If the dealer also has a natural Blackjack (21 in first two cards), it is a **Tie**.
- Otherwise, **you win**.

### Dealer Rules
- The dealer always draws cards until their total is **at least 17**.
- If the dealer goes over 21, they **bust** and you win.

---

## Example Gameplay

```
--------------------------------------------------------------

---------------- New Game ----------------

--------------------------------------------------------------
Dealer's Hand :
Jack of Spades
  - [Hidden]
Your Hand :
7 of Hearts     9 of Diamonds
Your Total is : 16

Enter Hit or Stand (H/S) ?
h

You Drew : 5 of Clubs
Your Hand :
7 of Hearts     9 of Diamonds     5 of Clubs
Your Total is : 21

------------------  Dealer's Game  ------------------
Dealer's Hand :
Jack of Spades     6 of Hearts
Dealer's Total : 16

Dealer's Total is : 22

The dealer is busted !
--------------------------------------------------------------
You Won !
--------------------------------------------------------------
```

---

## Project Structure

```
Blackjack.go       — All game logic, structs, and entry point
README.md     — This file
```

### Key Types

| Type | Description |
|------|-------------|
| `Card` | Represents a single card with Suit, Rank, and Value |
| `Deck` | A collection of 52 cards with shuffle and draw methods |
| `Participant` | Base struct with Name, Cards, Score, Addcard, Showcard |
| `Player` | Embeds Participant — represents the human player |
| `Dealer` | Embeds Participant — has extra `Dealersplay` method |
| `Players` | Interface implemented by both Player and Dealer |

---

## Notes

- Only Go's standard library is used — no external packages.
- The deck is freshly shuffled at the start of every round.
- After each round, you are asked if you want to play again.
