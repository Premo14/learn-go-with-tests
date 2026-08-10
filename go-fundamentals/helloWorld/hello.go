package main

import "fmt"

const englishHelloPrefix = "Hello, "
const spanishHelloPrefix = "Hola "

func Hello(lang, name string) string {

	switch lang {
	case "spanish":
		if name == "" {
			return spanishHelloPrefix + "Mundo"
		}
		return fmt.Sprintf("%s%s", spanishHelloPrefix, name)
	default:
		if name == "" {
			return englishHelloPrefix + "World"
		}
		return fmt.Sprintf("%s%s", englishHelloPrefix, name)
	}
}

func main() {
}
