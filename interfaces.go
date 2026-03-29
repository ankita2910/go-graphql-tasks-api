package main
import "fmt"

type Cat struct{}
type Speaker interface {
    Speak() string
}

func (c Cat) Speak() string {
    return "Meow!"
}

func makeItSpeak(s Speaker) {
    fmt.Println(s.Speak())
}
func main() {
    cat := Cat{}
    makeItSpeak(cat) // compile error: Cat does not implement Speaker
}