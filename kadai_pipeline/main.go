package main

import (
	"bufio"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// テスト用のダミーファイルを作成する関数
func generateDummyFiles(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 5つのファイルを作成
	for i := 1; i <= 5; i++ {
		filename := filepath.Join(dir, fmt.Sprintf("file%d.txt", i))
		// ダミーの単語データ（"word" という単語を i*10 個書き込む)
		content := strings.Repeat("word ", i*10)
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

// テキストファイルのパスをチャネルに送信する関数
func findFiles(ctx context.Context, dir string, paths chan <- string) {
	defer close(paths)

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// ディレクトリはスキップ
		if d.IsDir() {
			return nil
		}
		// .txtファイルのみ対象
		if filepath.Ext(path) == ".txt" {
			select {
			case <- ctx.Done():
				// キャンセルされたら探索を打ち切る
				return ctx.Err()
			case paths <- path: // パスを送信
			}
		}
		return nil
	})

	if err != nil {
		fmt.Printf("探索エラー：%v\n", err)
	}
}

// 単語数カウント用の関数
func countWords(ctx context.Context, paths <- chan string, results chan <- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for path := range paths {
		select {
		case <- ctx.Done():
			// キャンセルされたら処理を打ち切る
			return
		default:
			// ファイルを読み込む
			file, err := os.Open(path)
			if err != nil {
				fmt.Printf("ファイルオープンエラー：%v\n", err)
				return
			}
			defer file.Close()

			// bufio.NewScanner()関数でスキャナを生成
			scanner := bufio.NewScanner(file)
			// スキャナの分割関数を単語単位に設定
			scanner.Split(bufio.ScanWords)

			count := 0
			for scanner.Scan() {
				count ++
			}
			results <- count
		}
	}
}

func main() {
	// ダミーファイルを生成
	if err := generateDummyFiles("dummy"); err != nil {
		fmt.Println("テストデータ作成エラー：", err)
		return 
	}
	// 終了後にダミーファイル削除
	defer os.RemoveAll("dummy")

	// タイムアウトするContextを作成
	ctx, cancel := context.WithTimeout(context.Background(), 1 * time.Microsecond)
	defer cancel()

	paths := make(chan string) // ファイルパス用チャネル
	results := make(chan int)  // 単語数結果用チャネル
	var wg sync.WaitGroup

	go findFiles(ctx, "dummy", paths)

	numWorkers := 4
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go countWords(ctx, paths, results, &wg)
	}

	go func() {
		wg.Wait() // すべてのWorkerが終了するのを待つ
		close(results) // 結果チャネルを閉じる
	}()

	totalWords := 0
	fileCount := 0
	for count := range results {
		totalWords += count
		fileCount++
	}

	fmt.Println("処理完了")
	fmt.Printf("処理ファイル数: %d\n", fileCount)
	fmt.Printf("総単語数: %d\n", totalWords)
}