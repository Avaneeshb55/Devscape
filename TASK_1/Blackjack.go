package main

import(
	"fmt"
	"time"
	"os"
	"bufio"
	"math/rand"
"strings"
)

type Card struct{
	Suit string
	Rank string 
    Value int
}   

func (c Card) Cardname()string{
	return fmt.Sprintf("%s of %s",c.Rank,c.Suit)
}

type Deck struct{
	Cards []Card
}

func NewDeck() *Deck {
	suits:=[]string{"Hearts","Diamonds","Clubs","Spades"}
	ranks:=[]string{"2","3","4","5","6","7","8","9","10","Jack","Queen","King","Ace"}
	values:=[]int{2,3,4,5,6,7,8,9,10,10,10,10,11}

	d:=&Deck{}
	for _,suit:=range suits {
		for i, rank:=range ranks {
			d.Cards=append(d.Cards,Card{Suit:suit,Rank:rank,Value:values[i]})
		}
	}
return d
}

func (d *Deck) Shuffledeck() {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(d.Cards),func(i int,j int) {
		d.Cards[i],d.Cards[j]=d.Cards[j],d.Cards[i]
	})
}

type Participant struct {
	Name string
	Cards []Card
}

type Player struct{
	Participant
}

type Dealer struct{
	Participant
}


func (p *Participant) Score() int{
	total:=0
	ace:=0
	for _,c:=range p.Cards{
		total+=c.Value
		if c.Rank=="Ace"{
			ace++
		}
	}
for ;total>21 && ace>0;{
	total-=10
	ace--
}
return total
}

func (d *Deck) Getcard()Card{
c:=d.Cards[0]
d.Cards=d.Cards[1:]
return c
}

func (p *Participant) Addcard(c Card){
	p.Cards=append(p.Cards,c)
}

func (p *Participant) Showcard(hidesecond bool){
 if p.Name=="Player" {
	fmt.Printf("Your Hand :\n")
 }else{
	fmt.Printf("Dealer's Hand :\n")
 }
for i,c:=range p.Cards{
	if i==1 && hidesecond{
fmt.Printf("  - [Hidden]\n")
	}else{
fmt.Printf("%s of %s     ",c.Rank,c.Suit)
}
}
fmt.Println()
}

func (dealer *Dealer) Dealersplay(d *Deck) int{
card:=d.Getcard()
dealer.Addcard(card)
fmt.Println()
dealer.Showcard(false)
dealertotal:=dealer.Score()
fmt.Printf("Dealer's Total is : %v\n",dealertotal)
fmt.Println()
return dealertotal
}

func Printline(){
	fmt.Printf("--------------------------------------------------------------\n")
}

type Players interface{
Score() int                                        
Showcard(bool)
Addcard(Card)
}


func main(){
scanner:=bufio.NewScanner(os.Stdin)
for{
	player:=&Player{Participant{Name:"Player"}}	
dealer:=&Dealer{Participant{Name:"Dealer"}}
participants:=[]Players{player,dealer}
repeat:=true
	 deck:=NewDeck()
	 deck.Shuffledeck()
for _,p:=range participants{
	p.Addcard(deck.Getcard())
	p.Addcard(deck.Getcard())
}
Printline()
fmt.Println("\n---------------- New Game ----------------\n")
Printline()
		dealer.Showcard(true)
		dealertotal:=dealer.Score()
			player.Showcard(false) 
playertotal:=player.Score()
		fmt.Printf("Your Total is : %d\n",playertotal)
 

/* Initially since the Player has only two cards it's impossible that he gets a score greater than 21 */
if playertotal==21{
	fmt.Printf("You have got a Blackjack !\n")
	fmt.Println()
	
	fmt.Printf("------------------  Dealer's Game  ------------------\n")
	fmt.Println()
	dealer.Showcard(false)
	fmt.Printf("Dealer's Total : %d\n",dealertotal)
	for dealertotal<17{
		dealertotal=dealer.Dealersplay(deck)
	}
	if dealertotal==21{
		fmt.Printf("Dealer has a Blackjack !\n")
		Printline()
		fmt.Printf("It's a Tie\n")
		Printline()
	}else if dealertotal<21{
		Printline()
		fmt.Printf("You Won !\n")
		Printline()
	}else {
		fmt.Printf("Dealer is busted !\n")
		Printline()
		fmt.Printf("You Won !\n")
		Printline()
	}
}else{
	if playertotal<21{
		
		for {
			fmt.Printf("Enter Hit or Stand (H/S) ?\n")
            scanner.Scan()
            choice := strings.TrimSpace(strings.ToLower(scanner.Text()))
if choice=="h" || choice=="hit"{
	   card:=deck.Getcard()
        fmt.Printf("\nYou Drew : %s of %s\n", card.Rank, card.Suit)
        player.Addcard(card)
        player.Showcard(false)
        playertotal = player.Score()
        fmt.Printf("Your Total is : %v\n", playertotal)
        fmt.Println()
		if playertotal==21{
fmt.Printf("------------------  Dealer's Game  ------------------\n")
	dealer.Showcard(false)
	fmt.Printf("Dealer's Total : %d\n",dealertotal)
	if dealertotal==21{
		fmt.Printf("But the dealer has a Blackjack !\n")
			Printline()
		    fmt.Printf("Dealer Wins !\n")
		    Printline()
			break
	}else {
		for dealertotal<17{
		dealertotal=dealer.Dealersplay(deck)
	}
	if dealertotal==21{
		Printline()
		fmt.Printf("It's a Tie\n")
		Printline()
		break
	}else if dealertotal>21{
		    fmt.Printf("The dealer is busted !\n")
			Printline()
		    fmt.Printf("You Won !\n")
		    Printline()
			break
	}else if dealertotal<21{
		    Printline()
		    fmt.Printf("You Won !\n")
		    Printline()
			break
	}
	}
		}else if playertotal>21{
			fmt.Printf("You have been busted !\n")
			Printline()
		    fmt.Printf("Dealer Wins !\n")
		    Printline()
			break
		}
}else if choice=="stand" || choice=="s"{
fmt.Printf("You choose to Stand !\n")
fmt.Println()
fmt.Printf("------------------  Dealer's Game ------------------\n")
dealer.Showcard(false)
fmt.Printf("Dealer's Total : %d\n",dealertotal)
for dealertotal<17{
		dealertotal=dealer.Dealersplay(deck)
	}
	if dealertotal>21{
		    fmt.Printf("Dealer is busted !\n")
		    Printline()
		    fmt.Printf("You Won !\n")
		    Printline()
			break
	}else if dealertotal>playertotal{
             if dealertotal==21 && len(dealer.Cards)==2{
                  fmt.Printf("The dealer has a Blackjack !\n")
				  Printline()
		          fmt.Printf("Dealer Wins !\n")
		          Printline()
				  break
			 }else{
				  Printline()
		          fmt.Printf("Dealer Wins !\n")
		          Printline()
				  break
			 }
	}else if dealertotal<playertotal{
            Printline()
		    fmt.Printf("You Won !\n")
		    Printline()
			break
	}else if playertotal==dealertotal{
		    Printline()
		    fmt.Printf("It's a Tie !\n")
		    Printline()
			break
	}
}else {
	fmt.Printf("Inavlid input !\n")
}

		}
	}
}


fmt.Printf("Want to play one more  ? Yes or No (Y/N) \n")
	for {
		scanner.Scan()
	again:=strings.TrimSpace(strings.ToLower(scanner.Text()))
	if again=="no" || again=="n" {
	fmt.Printf("**********  Thanks for playing !  ***********\n")
	fmt.Println()
repeat=false
	break
	}else if again=="y" || again=="yes" {
		repeat=true
break
	}else {
		fmt.Printf("Not a valid input ! Enter Yes or No (Y/N)\n")
}
}

if !repeat{
	break
}

println()
}

}

