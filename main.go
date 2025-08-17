package main

import (
	"flag"
	_ "flag"
	"log"
	"strings"
)

//func getInput(prompt string, r *bufio.Reader) string {
//	fmt.Print(prompt)
//	input, err := r.ReadString('\n')
//	if err != nil {
//		fmt.Println("Error reading input:", err)
//		panic(err)
//	}
//	return input
//}

func main() {
	var folder string
	var email string
	var replace string
	flag.StringVar(&folder, "add", "", "add a new folder to scan for Git repositories")
	flag.StringVar(&replace, "replace", "", "replace 'old;new' filepath in the .gogitlocalstats file")
	flag.StringVar(&email, "email", "your@email.com", "the email to scan")
	flag.Parse()

	if replace != "" {
		parts := strings.SplitN(replace, ";", 2)
		if len(parts) != 2 {
			log.Fatal("Invalid format for -replace, expected old:new")
		}
		replaceFilePath(parts[0], parts[1])
		return
	}

	if folder != "" {
		scan(folder)
		return
	}

	stats(email)
}
