package model
import(
	"fmt"
	"bufio"
)
func GetInput(scanner *bufio.Scanner) (string, bool){
		fmt.Print("Enter your username: ")
		if scanner.Scan(){
			return scanner.Text(), true
		}
	
	return "", false
}