package main

import (
    "fmt"
    "strconv"
)

func main() {
    fmt.Println("=== Step4: 型変換テクニック ===")
    fmt.Println()
    
    // 数値間の型変換
    var x int = 42
    var y float64 = float64(x)  // int → float64
    var z int = int(y)          // float64 → int
    
    fmt.Printf("元の値(int): %d\n", x)
    fmt.Printf("float64に変換: %f\n", y)
    fmt.Printf("intに戻した値: %d\n", z)
    fmt.Println()
    
    // 文字列と数値の変換
    fmt.Println("【文字列と数値の相互変換】")
    
    // 数値 → 文字列
    num := 123
    str := strconv.Itoa(num)
    fmt.Printf("数値 %d → 文字列 '%s'\n", num, str)
    
    // 文字列 → 数値
    text := "456"
    value, err := strconv.Atoi(text)
    if err == nil {
        fmt.Printf("文字列 '%s' → 数値 %d\n", text, value)
    }
    
    // 小数の変換
    floatStr := "3.14"
    floatVal, _ := strconv.ParseFloat(floatStr, 64)
    fmt.Printf("文字列 '%s' → 小数 %f\n", floatStr, floatVal)
    
    fmt.Println()
    fmt.Println("【型の確認】")
    fmt.Printf("変数xの型: %T\n", x)
    fmt.Printf("変数yの型: %T\n", y)
    fmt.Printf("変数strの型: %T\n", str)
}