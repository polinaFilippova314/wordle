package io 
import (
	"os"
	"strconv"
	"bufio"
	"encoding/csv"
	"fmt"
)
func GetWord(number string) string{
	var word string
	file, err := os.Open("wordle-words.txt")
	if err!=nil{
		return word
	}
	defer file.Close()
	num, error := strconv.Atoi(number)
	if error !=nil{
		return word
	}
	scanner := bufio.NewScanner(file)
	lineCount := 0
	for scanner.Scan(){
		lineCount++
		if lineCount == num{
			word = scanner.Text()
			return word
		} else {
			scanner.Text()
		}
	}
	if err := scanner.Err(); err != nil{
		fmt.Println("scan error:", err)
		return word
	}
	return word
}
func SaveAllImformation(name string, number int, status int){
	file, err := os.OpenFile("stats.csv", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil{
		return
	}
	defer file.Close()
	attempt := strconv.Itoa(number)
	statusStr := strconv.Itoa(status)
	writer:= csv.NewWriter(file)
	defer writer.Flush()

	newDataUser := []string{name, attempt, statusStr}

	err = writer.Write(newDataUser)
	if err != nil{
		return
	}
}
func CreateStat(name string) (int, int, float64) {
	file, err := os.Open("stats.csv")
	if err != nil{
		fmt.Println(err)
	}
	defer file.Close()
	reader:=csv.NewReader(file)
	lines, err := reader.ReadAll()
	if err != nil{
		fmt.Println(err)
	}
	var gamesPlayed int
	var gamesWon int
	var average float64
	var allAttempts int
	for _, v := range lines{
		if v[0]==name{
			num1, _:=strconv.Atoi(v[1])
			num2, _:= strconv.Atoi(v[2])
			gamesPlayed++
			allAttempts+=num1
			gamesWon+=num2
		}
		average=float64(allAttempts)/float64(gamesPlayed)
	}
	return gamesPlayed, gamesWon, average
}
func ShowStat(name string, gamesPlayed int, gamesWon int, average float64, scanner *bufio.Scanner) bool{
	fmt.Println("Do you want to see your stats? (yes/no):")
	var answer string
	for{
		if scanner.Scan(){
			answer = scanner.Text()
		} else {
			return false
		}
		if answer=="yes" || answer=="no"{
			break
		} else {
			fmt.Println("Write yes or no")
		}
	}
	if answer=="no"{
		fmt.Println("Bye Bye")
	} else {
		gamesPlayed, gamesWon, average = CreateStat(name)
		fmt.Printf("Stats for: %s\nGames played: %d\nGames won: %d\nAverage attempts per game: %g.\n", name, gamesPlayed, gamesWon, average)

	}
	return true
}
func Exit(scanner *bufio.Scanner){
	exit := " "
	for exit!=""{
		fmt.Print("Press Enter to exit...\n")
		if scanner.Scan(){
			exit = scanner.Text()
		} else {
			break
		}
	}
}