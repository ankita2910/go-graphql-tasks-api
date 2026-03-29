package main

import "fmt"

const (
    A = iota * 2
    B
    C
)

func main() {
    fmt.Println("A:", A)
    fmt.Println("B:", B)
    fmt.Println("C:", C)
}