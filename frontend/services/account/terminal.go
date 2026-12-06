package login

import (
	"bufio"
	"fmt"
	"html"
	"log"
	"os"
)


type User struct{
	UserName,
	SecretKey string
}
//implements Post method
func (u User)Input()*User{
	return &User{
		UserName: html.EscapeString(u.UserName),
		SecretKey: html.EscapeString(u.SecretKey),
	}
	
}
func Post()*User{
	usr := &User{}
	fmt.Println("\nEnter username:")
	scanner := bufio.NewScanner(os.Stdin)
	//check for any scanner err 
	if err := scanner.Err(); err != nil{
		log.Println(scanner.Err().Error())
		return nil
	}
	for scanner.Scan() {
		usr.UserName = scanner.Text()
		break
	}
	fmt.Println("Enter password:")
	//get password
	for scanner.Scan() {
		usr.SecretKey = scanner.Text()
		break
	}
	
	return &User{
		UserName: usr.UserName,
		SecretKey: usr.SecretKey,
	}

}

