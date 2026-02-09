package game
import(
	"fmt"
	"strings"
	"bufio"
)
const Reset = "\033[0m"
const Green = "\u001B[32m"
const Yellow = "\u001B[33m"
const White = "\u001B[37m"

func IsLowerCase(str string) bool{
	var x int
	for i:=0; i<len(str); i++{
		if rune(str[i])>='a' && rune(str[i])<='z'{
			x++
		}
	}
	if x==len(str){
		return true
	}
	return false
}
func IsValideStr(str string) bool{
	if len(str)!=5{
		fmt.Print("Your guess must be exactly 5 letters long.")
		return false
	} else if IsLowerCase(str){
		return true
	} else{
		fmt.Print("Your guess must only contain lowercase letters.")
		return false
	}
	
}
func CheckWord(str string, word string) (string, bool, string){
	newStr := ""
	strForAlphabet := ""
	if str==word{
		return str, true, strForAlphabet
	}
	for i:=0; i<len(word); i++{
		if word[i]==str[i]{
			newStr+=Green +strings.ToUpper(string(str[i])) + Reset
		} else if strings.ContainsRune(word, rune(str[i])){
			newStr += Yellow + strings.ToUpper(string(str[i])) + Reset
		} else{
			newStr += White + strings.ToUpper(string(str[i])) + Reset
			strForAlphabet += string(str[i])
		}
	}
	return newStr, false, strForAlphabet
}

func LettersLeft(str string, arr []string) []string{
	for i:=0; i<len(str); i++{
		for j:=0; j<len(arr); j++{
			if string(rune(str[i])-32)==arr[j]{
				arr = append(arr[:j], arr[j+1:] ...)
			}
		}
	}
	return arr
}
func Game(word string, scanner *bufio.Scanner) (int, int, bool){
	fmt.Print("Welcome to Wordle! Guess the 5-letter word.\n")
	attempt := 6
	arrAlphabet  := []string { "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z" }
	var guess string
	for attempt!=0{
		
		for{
			fmt.Println("\nEnter your guess: ")
			if scanner.Scan(){
				guess = scanner.Text()
			} else {
				return 0, 0, false
			}
			if IsValideStr(guess) && guess!="\n" && guess!=""{
				break
			}
		}
		checkedGuess, isRight, leftLetters := CheckWord(guess, word)
		if isRight{
			fmt.Println("Congraulations! You've guessed the word correctly.")
			return attempt, 1, true
		} else {
			arrAlphabet = LettersLeft(leftLetters, arrAlphabet)
			attempt--
			fmt.Printf("Feedback: %s\nRemaining letters: %s\nAttempts remaining: %d\n", checkedGuess, strings.Join(arrAlphabet, ", "), attempt)
		}
		
	}
	return attempt, 0, true
}