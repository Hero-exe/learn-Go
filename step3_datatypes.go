package main

import "fmt"

func main() {
    fmt.Println("=== Step3: データ型マスター ===")
    fmt.Println()
    
    // 基本データ型
    fmt.Println("【基本型】")
    
    // 文字列型
    var name string = "Goちゃん"
    fmt.Printf("文字列(string): %s\n", name)
    
    // 整数型
    var age int = 25
    var bigNum int64 = 123456789
    fmt.Printf("整数(int): %d\n", age)
    fmt.Printf("大きい整数(int64): %d\n", bigNum)
    
    // 浮動小数点型
    var score float32 = 95.5
    var pi float64 = 3.14159265359
    fmt.Printf("小数(float32): %.1f\n", score)
    fmt.Printf("高精度小数(float64): %.10f\n", pi)
    
    // 真偽値型
    var isStudent bool = true
    var isTeacher bool = false
    fmt.Printf("真偽値(bool): 学生=%t, 先生=%t\n", isStudent, isTeacher)
    
    fmt.Println()
    fmt.Println("【特殊な型】")
    
    // rune型（文字）
    var grade rune = 'A'
    fmt.Printf("文字(rune): %c\n", grade)
    
    // byte型
    var data byte = 255
    fmt.Printf("バイト(byte): %d\n", data)
    
    fmt.Println()
    fmt.Println("【ゼロ値】")
    var zeroString string
    var zeroInt int
    var zeroBool bool
    var zeroFloat float64
    fmt.Printf("文字列のゼロ値: '%s'\n", zeroString)
    fmt.Printf("整数のゼロ値: %d\n", zeroInt)
    fmt.Printf("真偽値のゼロ値: %t\n", zeroBool)
    fmt.Printf("小数のゼロ値: %f\n", zeroFloat)
}