package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// URLにアクセスしたかを記録するための構造体
type SafeUrlMap struct {
	visited map[string]bool
	mu sync.Mutex
}

// 未訪問ならtrueを返し、訪問済みにする。訪問済みならfalseを返す
func (s *SafeUrlMap) Visit(url string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.visited[url] {
		return false
	}
	s.visited[url] = true
	return true
}

// URLを受け取り、そのページに含まれるリンク（文字列のスライス）を返します
func fetch(url string) []string {
	// 処理時間をランダムにシミュレーション（0～1.3秒）
	// ※タイムアウト(1秒)の挙動を確認するため
	time.Sleep(time.Duration(rand.Intn(1300)) * time.Millisecond)

	// 疑似的なリンクデータ
	links := map[string][]string{
		"https://example.com":       {"https://example.com/a", "https://example.com/b"},
    "https://example.com/a":     {"https://example.com/c"},
    "https://example.com/b":     {"https://example.com/a"}, // 重複リンク
    "https://example.com/c":     {},
	}

	return links[url]
}

// クロール関数
func Crawl(url string, safeMap *SafeUrlMap, wg *sync.WaitGroup) {
	defer wg.Done()

	// 重複チェック
	if !safeMap.Visit(url) {
		fmt.Printf("重複スキップ: %s\n", url)
		return 
	}

	fmt.Printf("取得開始: %s\n", url)

	// タイムアウト処理のためのチャネル
	ch := make(chan []string, 1)

	// fetchを別Goルーチンで実行
	go func() {
		ch <- fetch(url)
	}()

	// select文によるタイムアウト制御
	select {
	case links := <- ch:
		fmt.Printf("取得成功: %s -> リンク数: %d\n", url, len(links))
		// 見つかったリンクに対して再帰的にGoルーチンを起動
		for _, link := range links {
			wg.Add(1)
			go Crawl(link, safeMap, wg)
		}
	case <- time.After(1 * time.Second):
		fmt.Printf("タイムアウト: %s\n", url)
	}
}

func main() {
	// 初期化
	safeMap := &SafeUrlMap{visited: make(map[string]bool)}
	var wg sync.WaitGroup

	// 最初のクロールを開始
	wg.Add(1)
	go Crawl("https://example.com", safeMap, &wg)

	// 全ての完了を待機
	wg.Wait()
	fmt.Println("すべてのクロールが完了しました")
}