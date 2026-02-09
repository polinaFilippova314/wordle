package main
import(
	"fmt"
	"os"
	"strconv"
	"bufio"
	u "koodWordle/model"
	g "koodWordle/game"
	"koodWordle/io"
)
func main(){
	arg := os.Args[1:]
	if len(arg)>1 || len(arg)==0 {
		fmt.Println("Please provide a number as command line argument")
		return 
	} 
	_, err := strconv.Atoi(arg[0])
	if err!=nil{
		fmt.Println("Invalid command-line argument. Please launch with a valid number.")
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	name, exitPoint:= u.GetInput(scanner)
	if !exitPoint{
		return
	}
	word := io.GetWord(arg[0])
	if word==""{
		fmt.Println("Invalid word number.")
		io.Exit(scanner)
		return
	}
	attempt, status, exitPointGame := g.Game(word, scanner)
	if !exitPointGame{
		return
	}
	io.SaveAllImformation(name, attempt, status)
	gamesPlayed, gamesWon, average := io.CreateStat(name)
	exitPointStat := io.ShowStat(name, gamesPlayed, gamesWon, average, scanner)
	if !exitPointStat{
		return
	}
	io.Exit(scanner)
}