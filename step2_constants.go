package main

import "fmt"

func main() {
    fmt.Println("=== Step2: 定数の基本 ===")
    
    // 定数の宣言
    const pi = 3.14159
    const greeting = "こんにちは！"
    
    fmt.Printf("円周率: %.2f\n", pi)
    fmt.Printf("挨拶: %s\n", greeting)
    
    // 複数定数の宣言
    const (
        Monday    = "月曜日"
        Tuesday   = "火曜日"
        Wednesday = "水曜日"
    )
    
    fmt.Printf("今日は%sです\n", Monday)
    
    // 定数は変更できない（コメントアウト）
    // pi = 3.14  // これはエラーになる
    
    fmt.Println("定数は一度決めたら変更できないよ！")
}