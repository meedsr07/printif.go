package main

import (
    "fmt"
    "z01"
)

func main() {
    fmt.Println(z01.Printif("abcdefz"))
    fmt.Println(z01.Printif("abc"))
    fmt.Println(z01.Printif(""))
    fmt.Println(z01.Printif("14"))
}