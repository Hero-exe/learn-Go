package main

import "fmt"

func main() {
    fmt.Println("=== Step1: 変数の基本 ===")
    
    // varキーワードで変数宣言
    var name string = "Goちゃん"
    var age int = 15
    
    fmt.Printf("名前: %s, 年齢: %d歳\n", name, age)
    
    // 短縮宣言（:=）
    hobby := "プログラミング"
    fmt.Printf("趣味: %s\n", hobby)
}