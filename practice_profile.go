package main

import "fmt"

func main() {
    fmt.Println("=== 練習問題: 自己紹介プログラム ===")
    fmt.Println("以下の情報を変数に格納して表示してみよう！")
    fmt.Println()
    
    // TODO: ここに自分の情報を変数で宣言してね！
    // ヒント: 名前、年齢、趣味、好きな言語、身長（小数）などを使おう
    
    // 例：
    name := "あなたの名前"
    age := 20
    hobby := "あなたの趣味"
    language := "好きなプログラミング言語"
    height := 170.5
    isLearning := true
    
    // 定数も使ってみよう
    const school = "あなたの学校や会社"
    
    fmt.Println("【自己紹介】")
    fmt.Printf("名前: %s\n", name)
    fmt.Printf("年齢: %d歳\n", age)
    fmt.Printf("趣味: %s\n", hobby)
    fmt.Printf("好きな言語: %s\n", language)
    fmt.Printf("身長: %.1fcm\n", height)
    fmt.Printf("学習中: %t\n", isLearning)
    fmt.Printf("所属: %s\n", school)
    
    fmt.Println()
    fmt.Println("チャレンジ: 上の値を自分の情報に変更してみよう！")
}