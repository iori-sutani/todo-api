package main

import (
	"bytes"         // バイト列のバッファを作るため(HTTPリクエストのボディに使う)
	"encoding/json" // Go->JSONの変換/JSON->Goの変換を行うため
	"fmt"
	"net/http" // HTTPクライアントとしてリクエストを送信するため
	"os"       // os.Exit(1)でプログラムを終了するため。

	"github.com/spf13/cobra"
)

// APIサーバーのURLを定数として、各コマンドから使いまわす。
const baseURL = "http://localhost:8080"

func main() {
	// Todoというルートcommandを作成。->./todoというコマンドができる。
	rootCmd := &cobra.Command{Use: "todo"}

	// 各サブコマンドをルートに登録。
	rootCmd.AddCommand(addCmd())
	rootCmd.AddCommand(listCmd())
	rootCmd.AddCommand(getCmd())
	rootCmd.AddCommand(updateCmd())
	rootCmd.AddCommand(deleteCmd())

	// コブラが自動でどのサブコマンドか判断->該当なしなら終了コード1で終了。
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// todo add <title>
func addCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <title>",      // コマンドの使い方を定義。->./todo add "買い物に行く"
		Short: "TODOを追加する",        // コマンドの説明。->./todo add -hで表示される。
		Args:  cobra.ExactArgs(1), // 引数の数を指定。->タイトルは1つだけ受け取る。
		Run: func(cmd *cobra.Command, args []string) {
			// args[0]はユーザーが打った引数に対応。"買い物に行く"->{"title":"買い物に行く"}のJSONを作る。
			body, _ := json.Marshal(map[string]string{"title": args[0]})
			// Post http:localhost:8080/todos {"title":"買い物に行く"}のリクエストを送る。
			resp, err := http.Post(baseURL+"/todos", "application/json", bytes.NewBuffer(body))
			if err != nil {
				fmt.Println("エラー:", err)
				return
			}
			// defer -> 関数が終わった時にレスポンスのBodyを閉じる。->リソースリークを防ぐ。
			defer resp.Body.Close()
			fmt.Println("作成しました（status:", resp.StatusCode, "）")
		},
	}
}

// todo list [--search=keyword]
func listCmd() *cobra.Command {
	// --searchオプションの値を格納する変数。->部分一致検索のキーワードが入る。
	var search string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "TODO一覧を表示する",
		Run: func(cmd *cobra.Command, args []string) {
			url := baseURL + "/todos"
			if search != "" {
				url += "?search=" + search
			}
			resp, err := http.Get(url)
			if err != nil {
				fmt.Println("エラー:", err)
				return
			}
			defer resp.Body.Close()
			// レスポンスのjsonをGoのmap[string]interface{}に変換する。interface{}はどんな型でも入る箱のようなもの。
			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			// result["todos"]はinterface{}型なので、.([]interface{})でスライスに変換する。->型アサーション
			todos := result["todos"].([]interface{})
			for _, t := range todos {
				todo := t.(map[string]interface{})
				fmt.Printf("id:%v  %v\n", todo["ID"], todo["title"])
			}
		},
	}
	cmd.Flags().StringVar(&search, "search", "", "タイトルで部分一致検索")
	return cmd
}

// todo get <id>
func getCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "TODOをIDで取得する",
		Args:  cobra.ExactArgs(1), // idの引数を1つだけ受け取る。
		Run: func(cmd *cobra.Command, args []string) {
			id := args[0]
			resp, err := http.Get(baseURL + "/todos/" + id)
			if err != nil {
				fmt.Println("エラー:", err)
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode == 404 {
				fmt.Println("TODOが見つかりませんでした")
				return
			}
			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			todo := result["todo"].(map[string]interface{})
			fmt.Printf("id:%v  %v\n", todo["ID"], todo["title"])
		},
	}
}

// todo update <id> <new-title>
func updateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update <id> <new-title>",
		Short: "TODOのタイトルを変更する",
		Args:  cobra.ExactArgs(2), // idとnew-titleの2つの引数を受け取る。
		Run: func(cmd *cobra.Command, args []string) {
			id := args[0]
			body, _ := json.Marshal(map[string]string{"title": args[1]})
			// postと違ってhttp.Putがないので、http.NewRequestでリクエストを作ってからhttp.DefaultClient.Doでセット。
			req, _ := http.NewRequest(http.MethodPut, baseURL+"/todos/"+id, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				fmt.Println("エラー:", err)
				return
			}
			defer resp.Body.Close()
			fmt.Println("更新しました（status:", resp.StatusCode, "）")
		},
	}
}

// todo delete <id>
func deleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "TODOを削除する",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id := args[0]
			// DELETEはbodyがないので第3引数はnil。http.NewRequestでリクエストを作ってからhttp.DefaultClient.Doでセット。
			req, _ := http.NewRequest(http.MethodDelete, baseURL+"/todos/"+id, nil)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				fmt.Println("エラー:", err)
				return
			}
			defer resp.Body.Close()
			fmt.Println("削除しました（status:", resp.StatusCode, "）")
		},
	}
}
